// moduleInputRefusal.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/mod/module"
)

// moduleInputRefusal is ConvertModule's error for a folder or go.mod it cannot start from, with nothing converted: no go.mod,
// no Go package, a go line newer than the converter's Go, a go.mod or a dependency the go command refuses. A visitor meets
// these in the first minutes, and the text says what to do, so it stands alone: a date and "Recursive module conversion failed:"
// before it made a missing file look like a crash.
type moduleInputRefusal struct{ text string }

func (r *moduleInputRefusal) Error() string { return r.text }

func refuseModuleInput(format string, args ...any) error {
	return &moduleInputRefusal{text: fmt.Sprintf(format, args...)}
}

// exitModuleConversion ends a -recurse run that failed, with exit code 1: a moduleInputRefusal by its text alone, any other
// error as the run's failure. The text is err's and not the refusal's own: a release converts from a copy, and err has the
// release's path written for the copy's (remapCopiedError).
func exitModuleConversion(err error) {
	var refusal *moduleInputRefusal

	if errors.As(err, &refusal) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	log.Fatalf("Recursive module conversion failed: %s\n", err)
}

// refuseFolderWithoutGoMod names dir, which no go.mod covers, and what to do there: the commands that write one where a program
// is, the modules below where dir is only a folder too high, and neither where dir holds nothing of Go. In the module cache a
// release that ships none has the go.mod the go command made for it (moduleCacheReleaseGoMod), and dir is one without that either.
func refuseFolderWithoutGoMod(dir, cacheDir string) error {
	if below := modulesBelow(dir); len(below) > 0 {
		return refuseModuleInput("%s has no go.mod file, but there %s below it. Convert %s:\n  %s", dir,
			plural(len(below), "is a module", "are modules"), plural(len(below), "that folder", "them one by one"), strings.Join(below, "\n  "))
	}

	if goFiles, _ := filepath.Glob(filepath.Join(globEscape(dir), "*.go")); len(goFiles) == 0 {
		return refuseModuleInput("%s has no Go files and no go.mod file. Name the folder of the program, the one with its go.mod file.", dir)
	}

	where := "To write it, run in that folder:"

	if isPathUnder(dir, cacheDir) {
		where = fmt.Sprintf("The folder lies in Go's module cache, which holds no go.mod for\n"+
			"it either (%s). To write one, copy the folder out of the cache and run in the copy:", filepath.Join(cacheDir, "cache", "download"))
	}

	return refuseModuleInput("%s has no go.mod file, and neither has a folder above it.\n"+
		"go2cs reads the program's name and the versions of its packages from that file. %s\n"+
		"  go mod init %s\n"+
		"  go mod tidy\n"+
		"No Go installed? \"go2cs toolchain env\" prints the path of a go command (GO=...) that does both.", dir, where, suggestedModulePath(dir))
}

// suggestedModulePath is a module path go mod init accepts for the program in dir: the folder's name under example.com, or
// a name of its own where the folder's cannot stand in a module path.
func suggestedModulePath(dir string) string {
	if suggested := path.Join("example.com", filepath.Base(dir)); module.CheckPath(suggested) == nil {
		return suggested
	}

	return "example.com/myprogram"
}

// modulesBelow are the folders with a go.mod up to two levels below dir, where a module sits in a folder of projects.
func modulesBelow(dir string) []string {
	var below []string

	for _, pattern := range []string{"*", filepath.Join("*", "*")} {
		found, _ := filepath.Glob(filepath.Join(globEscape(dir), pattern, "go.mod"))

		for _, goMod := range found {
			rel, err := filepath.Rel(dir, filepath.Dir(goMod))

			if err == nil && !slices.ContainsFunc(strings.Split(rel, string(os.PathSeparator)), skipsFolder) {
				below = append(below, filepath.Dir(goMod))
			}
		}
	}

	slices.Sort(below)

	return below
}

// globEscape is dir as filepath.Glob reads it literally: a folder may have a bracket in its name.
func globEscape(dir string) string {
	if os.PathSeparator == '\\' {
		return strings.ReplaceAll(dir, "[", "[[]")
	}

	return strings.NewReplacer(`\`, `\\`, "[", `\[`, "*", `\*`, "?", `\?`).Replace(dir)
}
