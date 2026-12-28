// cgoLeftOut.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

// Without -cgo a module is read as `CGO_ENABLED=0 go build` reads it, and a file that imports "C" is not there. A program of such
// files alone was "no packages found", and one with other files beside them converted with an undefined name, to C# that cannot
// build, with exit code 0. Both name the files and the option now.

const cgoLeftOutRemedy = "Convert again with the option -cgo. It needs a C compiler."

// importsC reports whether the Go file at path imports "C". A file that does not parse imports nothing.
func importsC(path string) bool {
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)

	return err == nil && slices.ContainsFunc(file.Imports, func(spec *ast.ImportSpec) bool { return spec.Path.Value == `"C"` })
}

// notePackage records what the end of the run says of pkg, a package of the convert-set: that it is a program (runHint.go), and the
// cgo files it is converted without.
func (m *ModuleConverter) notePackage(pkg *packages.Package) {
	if pkg.Name == "main" {
		if m.programs == nil {
			m.programs = make(map[string]bool)
		}

		m.programs[pkg.PkgPath] = true
	}

	m.noteCgoLeftOut(pkg)
}

// noteCgoLeftOut records the files of pkg, a package of the convert-set, that a load without cgo left out, when the package has
// errors without them. One that has a way without cgo, a file for !cgo, has none and converts as it always did.
func (m *ModuleConverter) noteCgoLeftOut(pkg *packages.Package) {
	if m.options.parseCgoTargets || len(pkg.Errors) == 0 {
		return
	}

	for _, path := range pkg.IgnoredFiles {
		if strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") && importsC(path) {
			if m.cgoLeftOut == nil {
				m.cgoLeftOut = make(map[string][]string)
			}

			m.cgoLeftOut[pkg.PkgPath] = append(m.cgoLeftOut[pkg.PkgPath], path)
		}
	}
}

// cgoLeftOutError names the files, and what to do.
func (m *ModuleConverter) cgoLeftOutError() error {
	var files []string

	for _, left := range m.cgoLeftOut {
		files = append(files, left...)
	}

	sort.Strings(files)

	return refuseModuleInput("%s cgo (import \"C\") and %s left out of the conversion, so what was written cannot build:\n  %s\n%s",
		plural(len(files), "This file uses", "These files use"), plural(len(files), "was", "were"), strings.Join(files, "\n  "), cgoLeftOutRemedy)
}

// refuseModuleWithoutPackages is the refusal of a module in which the loader found no package: its Go files all import "C", or
// it has none.
func refuseModuleWithoutPackages(moduleDir string, options Options) error {
	var files []string

	if !options.parseCgoTargets {
		filepath.WalkDir(moduleDir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}

			if entry.IsDir() {
				if path != moduleDir && (skipsFolder(entry.Name()) || fileExists(filepath.Join(path, "go.mod"))) {
					return filepath.SkipDir
				}

				return nil
			}

			if strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") && importsC(path) {
				files = append(files, path)
			}

			return nil
		})
	}

	if len(files) == 0 {
		return refuseModuleInput("no packages found in module at %q", moduleDir)
	}

	return refuseModuleInput("Every Go file of the program uses cgo (import \"C\"), so there is nothing to convert without it:\n  %s\n%s",
		strings.Join(files, "\n  "), cgoLeftOutRemedy)
}

// skipsFolder reports the folders `./...` does not enter.
func skipsFolder(name string) bool {
	return name == "vendor" || name == "testdata" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
}
