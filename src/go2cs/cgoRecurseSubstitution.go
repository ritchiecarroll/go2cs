// cgoRecurseSubstitution.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// refuseCgoSplitSubstitutions refuses a module SUBSTITUTED by a published package when the package was converted with the
// other cgo setting than this run type-checks with, and Go builds one of its packages from different files under the two
// (INC 1 review, finding 1; 4e98cf5fab).
//
// A substituted module's packages leave the convert-set (nugetSubstitution.go), so no per-package rule reads them. A
// //go:build cgo / !cgo pair in one would type-check against one file and bind the published other: silently, when the two
// declare the same names. A package converted without cgo, which every one is but a -Cgo pack, meets this under -recurse
// -cgo; a -Cgo pack meets it in a run without -cgo. There an importer that names nothing of the package is served all the same:
// `_ "github.com/mattn/go-sqlite3"` registers the real driver, where Go without cgo has a stub that says it needs cgo.
//
// One `go list` of the module's packages each way, in the closure load's environment, compares GoFiles and CgoFiles; a
// failing `go list` refuses too (fail closed).
func (m *ModuleConverter) refuseCgoSplitSubstitutions(moduleDir string, substitutions map[string]*nugetSubstitution) error {
	var pkgPaths []string

	for pkgPath, modulePath := range m.thirdPartyPackages {
		if substitution, substituted := substitutions[modulePath]; substituted && substitution.cgo != m.options.parseCgoTargets {
			pkgPaths = append(pkgPaths, pkgPath)
		}
	}

	if len(pkgPaths) == 0 {
		return nil
	}

	sort.Strings(pkgPaths)

	files := func(cgo bool) (map[string]string, error) {
		return m.listPackages(moduleDir, cgo, "{{join .GoFiles \",\"}} {{join .CgoFiles \",\"}}", pkgPaths)
	}

	off, err := files(false)

	if err != nil {
		return err
	}

	on, err := files(true)

	if err != nil {
		return err
	}

	split := map[string]bool{}

	for _, pkgPath := range pkgPaths {
		if off[pkgPath] != on[pkgPath] {
			split[pkgPath] = true
		}
	}

	if len(split) == 0 {
		return nil
	}

	var problems []string

	if m.options.parseCgoTargets {
		for _, pkgPath := range pkgPaths {
			if split[pkgPath] {
				problems = append(problems, fmt.Sprintf("-recurse -cgo: module %s is substituted by the published package %s, converted cgo-off, and Go builds its package %s from different files with cgo on; the importer would type-check against the cgo-on files and bind the cgo-off build (convert the module locally: -nuget-map off)",
					m.thirdPartyPackages[pkgPath], substitutions[m.thirdPartyPackages[pkgPath]].nugetID, pkgPath))
			}
		}
	} else {
		named, err := m.namedImports(moduleDir, substitutions, split)

		if err != nil {
			return err
		}

		for _, use := range named {
			problems = append(problems, fmt.Sprintf("-recurse=nuget: module %s is substituted by the published package %s, converted with cgo on, and Go builds its package %s from different files with cgo off; %s names the package, so it would type-check against the cgo-off files and bind the cgo-on build (convert with -cgo, or import the package for its registration alone, as _)",
				m.thirdPartyPackages[use.pkgPath], substitutions[m.thirdPartyPackages[use.pkgPath]].nugetID, use.pkgPath, use.importer))
		}
	}

	if len(problems) == 0 {
		return nil
	}

	for _, problem := range problems {
		reportDiagnostic("-", diagnosticCgoRefused, problem)
	}

	return fmt.Errorf("%s", strings.Join(problems, "; "))
}

// listPackages runs one `go list` of pkgPaths in the closure load's environment, with cgo on or off, and returns each
// package's rendering of format by its import path.
func (m *ModuleConverter) listPackages(moduleDir string, cgo bool, format string, pkgPaths []string) (map[string]string, error) {
	setting := "CGO_ENABLED=0"

	if cgo {
		setting = "CGO_ENABLED=1"
	}

	env := converterLoaderEnv()

	if parts := strings.Split(m.options.targetPlatform, "/"); len(parts) == 2 {
		env = converterLoaderEnv("GOOS="+parts[0], "GOARCH="+parts[1])
	}

	// The run's own build flags (-tags), as the closure load passes them: a split under the run's tag is invisible to a
	// listing without it (INC 1 review, one SHOULD).
	args := append([]string{"list", "-e"}, m.options.loaderBuildFlags()...)
	args = append(append(args, "-f", "{{.ImportPath}} "+format), pkgPaths...)
	cmd := exec.Command("go", args...)
	cmd.Env = append(append([]string{}, env...), setting)
	cmd.Dir = moduleDir
	out, err := cmd.Output()

	if err != nil {
		return nil, fmt.Errorf("-recurse=nuget: go list of the substituted modules' packages at %s: %w", setting, err)
	}

	listing := map[string]string{}

	for _, line := range strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n") {
		if path, rendered, found := strings.Cut(line, " "); found {
			listing[path] = rendered
		}
	}

	return listing, nil
}

// namedImport is an import of a substituted package by a file of this run that gives it a name.
type namedImport struct {
	pkgPath  string
	importer string // the importing file, as base name after its package's path
}

// namedImports returns the imports of the packages in split, other than as _, by every package that this run converts.
func (m *ModuleConverter) namedImports(moduleDir string, substitutions map[string]*nugetSubstitution, split map[string]bool) ([]namedImport, error) {
	var importers []string

	for pkgPath := range m.graph.packages {
		if _, substituted := substitutions[m.thirdPartyPackages[pkgPath]]; !substituted {
			importers = append(importers, pkgPath)
		}
	}

	if len(importers) == 0 {
		return nil, nil
	}

	sort.Strings(importers)
	listing, err := m.listPackages(moduleDir, false, "{{.Dir}}{{range .GoFiles}}\t{{.}}{{end}}", importers)

	if err != nil {
		return nil, err
	}

	var named []namedImport

	for _, importer := range importers {
		names := strings.Split(listing[importer], "\t")

		for _, name := range names[1:] {
			file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(names[0], name), nil, parser.ImportsOnly)

			if err != nil {
				return nil, fmt.Errorf("-recurse=nuget: the imports of %s: %w", filepath.Join(names[0], name), err)
			}

			for _, spec := range file.Imports {
				if path, err := strconv.Unquote(spec.Path.Value); err == nil && split[path] && (spec.Name == nil || spec.Name.Name != "_") {
					named = append(named, namedImport{pkgPath: path, importer: importer + "/" + name})
				}
			}
		}
	}

	return named, nil
}
