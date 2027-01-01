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
	"slices"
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
// `_ "github.com/mattn/go-sqlite3"` registers the real driver, where Go without cgo has a stub that says it needs cgo. A
// substituted package that names a split one counts as split too, and so on up: it was compiled over the cgo-on files.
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
		return m.listPackages(moduleDir, cgo, m.options.buildTags, packageFiles, pkgPaths)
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
		over, err := m.builtOverSplit(moduleDir, substitutions, split)

		if err != nil {
			return err
		}

		var importers []string

		for pkgPath := range m.graph.packages {
			if _, substituted := substitutions[m.thirdPartyPackages[pkgPath]]; !substituted {
				importers = append(importers, pkgPath)
			}
		}

		named, err := m.namedImports(moduleDir, importers, func(path string) bool { return over[path] != "" })

		if err != nil {
			return err
		}

		for _, use := range named {
			files := fmt.Sprintf("Go builds its package %s from different files with cgo off", use.pkgPath)

			if below := over[use.pkgPath]; below != use.pkgPath {
				files = fmt.Sprintf("its package %s is built over %s, which Go builds from different files with cgo off", use.pkgPath, below)
			}

			problems = append(problems, fmt.Sprintf("-recurse=nuget: module %s is substituted by the published package %s, and a package converted with cgo on is in it or below it: %s; %s names the package, so it would type-check against the cgo-off files and bind the cgo-on build (convert with -cgo, or import the package for its registration alone, as _)",
				m.thirdPartyPackages[use.pkgPath], substitutions[m.thirdPartyPackages[use.pkgPath]].nugetID, files, use.importer))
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

// builtOverSplit returns, for each package in split and each substituted package that names one of them directly or through other
// substituted packages, the split package it stands on (a split one stands on itself).
func (m *ModuleConverter) builtOverSplit(moduleDir string, substitutions map[string]*nugetSubstitution, split map[string]bool) (map[string]string, error) {
	over := map[string]string{}

	for pkgPath := range split {
		over[pkgPath] = pkgPath
	}

	var substituted []string

	for pkgPath, modulePath := range m.thirdPartyPackages {
		if _, found := substitutions[modulePath]; found {
			substituted = append(substituted, pkgPath)
		}
	}

	imports, err := m.namedImports(moduleDir, substituted, func(path string) bool {
		_, found := substitutions[m.thirdPartyPackages[path]]
		return found
	})

	if err != nil {
		return nil, err
	}

	for changed := true; changed; {
		changed = false

		for _, use := range imports {
			if over[use.pkgPath] != "" && over[use.importerPath] == "" {
				over[use.importerPath] = over[use.pkgPath]
				changed = true
			}
		}
	}

	return over, nil
}

// buildTagsUnfit says why a published package does not fit this run's -tags, or "": the package was converted with other tags, and
// Go builds one of its packages from different files under the two. github.com/mattn/go-sqlite3 chooses what its SQLite can do this
// way (-tags sqlite_fts5), and a program served the package without it would learn that from SQLite when it runs.
func (m *ModuleConverter) buildTagsUnfit(moduleDir string, substitution *nugetSubstitution) (string, error) {
	sorted := func(tags []string) []string {
		tags = slices.Clone(tags)
		slices.Sort(tags)
		return slices.Compact(tags)
	}

	if slices.Equal(sorted(substitution.tags), sorted(m.options.buildTags)) {
		return "", nil
	}

	var pkgPaths []string

	for pkgPath, modulePath := range m.thirdPartyPackages {
		if modulePath == substitution.module {
			pkgPaths = append(pkgPaths, pkgPath)
		}
	}

	if len(pkgPaths) == 0 {
		return "", nil
	}

	sort.Strings(pkgPaths)
	packed, err := m.listPackages(moduleDir, substitution.cgo, substitution.tags, packageFiles, pkgPaths)

	if err != nil {
		return "", err
	}

	wanted, err := m.listPackages(moduleDir, substitution.cgo, m.options.buildTags, packageFiles, pkgPaths)

	if err != nil {
		return "", err
	}

	for _, pkgPath := range pkgPaths {
		if packed[pkgPath] != wanted[pkgPath] {
			return fmt.Sprintf("%s %s was converted with the build tags %s, and Go builds its package %s from different files with this run's, %s",
				substitution.nugetID, substitution.packageVersion, tagList(substitution.tags), pkgPath, tagList(m.options.buildTags)), nil
		}
	}

	return "", nil
}

func tagList(tags []string) string {
	if len(tags) == 0 {
		return "(none)"
	}

	return strings.Join(tags, ",")
}

// packageFiles is the go list format of the files that Go builds a package from.
const packageFiles = `{{join .GoFiles ","}} {{join .CgoFiles ","}} {{join .CFiles ","}}`

// listPackages runs one `go list` of pkgPaths in the closure load's environment, with cgo on or off and under tags, and returns
// each package's rendering of format by its import path.
func (m *ModuleConverter) listPackages(moduleDir string, cgo bool, tags []string, format string, pkgPaths []string) (map[string]string, error) {
	setting := "CGO_ENABLED=0"

	if cgo {
		setting = "CGO_ENABLED=1"
	}

	env := converterLoaderEnv()

	if parts := strings.Split(m.options.targetPlatform, "/"); len(parts) == 2 {
		env = converterLoaderEnv("GOOS="+parts[0], "GOARCH="+parts[1])
	}

	// The build flags (-tags) as the closure load passes them: a split under the run's tag is invisible to a listing
	// without it (INC 1 review, one SHOULD).
	args := append([]string{"list", "-e"}, Options{buildTags: tags}.loaderBuildFlags()...)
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

// namedImport is an import of a substituted package by a file that gives it a name.
type namedImport struct {
	pkgPath      string
	importerPath string
	importer     string // the importing file, as base name after its package's path
}

// namedImports returns the imports, other than as _, that the packages in importers make of the packages wanted reports.
func (m *ModuleConverter) namedImports(moduleDir string, importers []string, wanted func(path string) bool) ([]namedImport, error) {
	if len(importers) == 0 {
		return nil, nil
	}

	sort.Strings(importers)
	listing, err := m.listPackages(moduleDir, false, m.options.buildTags, "{{.Dir}}{{range .GoFiles}}\t{{.}}{{end}}", importers)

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
				if path, err := strconv.Unquote(spec.Path.Value); err == nil && wanted(path) && (spec.Name == nil || spec.Name.Name != "_") {
					named = append(named, namedImport{pkgPath: path, importerPath: importer, importer: importer + "/" + name})
				}
			}
		}
	}

	return named, nil
}
