// unlistedImports.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

// A package of the convert-set that imports what no module in go.mod provides: nobody ran `go mod tidy`. The package converts
// best-effort like one with any other type error, but its C# cannot build whatever the rest holds, since the using and the
// reference it needs name nothing. So the run fails, after everything is written, and names the imports and the command.

// noteImport records importPath against pkgPath, which imports it, when no module in go.mod provides it, and returns it.
func (m *ModuleConverter) noteImport(pkgPath, importPath string, imported *packages.Package) string {
	if imported != nil && slices.ContainsFunc(imported.Errors, isUnlistedImport) {
		if m.unlisted == nil {
			m.unlisted = make(map[string][]string)
		}

		m.unlisted[pkgPath] = append(m.unlisted[pkgPath], importPath)
	}

	return importPath
}

// isUnlistedImport reports the go command's errors that `go mod tidy` cures: the package's module is not in go.mod, or its
// checksum not in go.sum. An import path that is no module's at all ("is not in std") is none of them.
func isUnlistedImport(err packages.Error) bool {
	return strings.Contains(err.Msg, "no required module provides package ") || strings.Contains(err.Msg, "missing go.sum entry for module providing package ")
}

// incompletePackages are the packages whose C# cannot build for want of an import or of their cgo files (cgoLeftOut.go).
func (m *ModuleConverter) incompletePackages() []string {
	packages := maps.Clone(m.unlisted)

	if packages == nil {
		packages = make(map[string][]string)
	}

	maps.Copy(packages, m.cgoLeftOut)

	return slices.Sorted(maps.Keys(packages))
}

// incomplete counts the incomplete packages that converted; a refused or failed one is counted as that.
func (m *ModuleConverter) incomplete() int {
	count := 0

	for _, pkgPath := range m.incompletePackages() {
		if !slices.Contains(m.failed, pkgPath) && !slices.ContainsFunc(m.refused, func(r refusedPackage) bool { return r.path == pkgPath }) {
			count++
		}
	}

	return count
}

// refusedNote is the note after the count of converted packages: those refused, and those incomplete.
func (m *ModuleConverter) refusedNote() string {
	note := ""

	if len(m.refused) > 0 {
		note = fmt.Sprintf(" (%d refused)", len(m.refused))
	}

	if incomplete := m.incomplete(); incomplete > 0 {
		note += fmt.Sprintf(" (%d incomplete)", incomplete)
	}

	return note
}

// finishRun ends a -recurse run: the functions left without a body, the module's own Go files for them, the files set aside, those changed by hand,
// what a package could not build without, and the run's error, or the next step where there is none (runHint.go). The
// phase A of a -tests -recurse run goes on whatever its go.mod lacks: phase B judges each tested package itself.
func (m *ModuleConverter) finishRun() error {
	fmt.Print(takeAsmStubSummary() + m.takePortableOffers() + m.unknownPortableNames())
	fmt.Print(takeStaleOutputSummary())
	fmt.Print(takeEditedOutputSummary())

	err := m.runError()

	if m.includeTestClosure {
		return err
	}

	var wanting []error

	if len(m.unlisted) > 0 {
		wanting = append(wanting, m.unlistedImportsError())
	}

	if len(m.cgoLeftOut) > 0 {
		wanting = append(wanting, m.cgoLeftOutError())
	}

	// The last one is the run's error, unless a package was refused or failed; the others are said before it.
	for _, want := range wanting {
		if err != nil || want != wanting[len(wanting)-1] {
			fmt.Fprintln(os.Stderr, remapCopiedPaths(want.Error()))
		} else {
			err = want
		}
	}

	if err == nil {
		fmt.Print(m.runHint())
	}

	return err
}

// unlistedImportsError names every unlisted import once, and what to do. A release of the module cache converts from a copy
// (copyModuleCacheRelease), and its go.mod is not the reader's to tidy: a module that requires it lists what it needs.
func (m *ModuleConverter) unlistedImportsError() error {
	var imports []string

	for _, unlisted := range m.unlisted {
		imports = append(imports, unlisted...)
	}

	sort.Strings(imports)
	imports = slices.Compact(imports)

	named := plural(len(imports), "a package", "packages")

	if copiedModuleRoot != "" {
		return refuseModuleInput("%s does not list %s it imports in its go.mod, so what was written cannot build:\n  %s\n"+
			"Convert a module of your own that requires this release: its go.mod lists them.", copiedModuleRoot, named, strings.Join(imports, "\n  "))
	}

	return refuseModuleInput("%s does not list %s the program imports, so what was written cannot build:\n  %s\n"+
		"Run in that folder, then convert again:\n  %s mod tidy", filepath.Join(moduleRootDir(m.options.mainModuleDir), "go.mod"),
		named, strings.Join(imports, "\n  "), goCommandForUser())
}
