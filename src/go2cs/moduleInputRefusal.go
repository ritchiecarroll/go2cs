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

// refuseFolderWithoutGoMod names dir, which no go.mod covers, and the commands that write one. In the module cache a release
// that ships none has the go.mod the go command made for it (moduleCacheReleaseGoMod), and dir is one without that either.
func refuseFolderWithoutGoMod(dir, cacheDir string) error {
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
