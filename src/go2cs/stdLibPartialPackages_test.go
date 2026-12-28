// stdLibPartialPackages_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/tools/go/packages"
)

// TestStdLibPartialPackagesAreQueued: a -stdlib run converts each stdLibPartialPackages package, which `go list std`
// leaves out at CGO_ENABLED=0.
func TestStdLibPartialPackagesAreQueued(t *testing.T) {
	converter := NewStdLibConverter(Options{goRoot: testGoRoot(t), targetPlatform: "linux/amd64"})

	if err := converter.scanStdLib(); err != nil {
		t.Fatal(err)
	}

	for importPath := range stdLibPartialPackages {
		if _, queued := converter.graph.packages[importPath]; !queued {
			t.Errorf("%s is not in the convert set", importPath)
		}
	}
}

// TestStdLibPartialPackagesConvertTheirFilesAlone loads each stdLibPartialPackages package as the standard-library
// driver does, on every platform of the published library, and asserts that the listed files are what is left to convert.
func TestStdLibPartialPackagesConvertTheirFilesAlone(t *testing.T) {
	goRoot := testGoRoot(t)

	for _, target := range []string{"windows/amd64", "linux/amd64", "linux/arm64", "darwin/amd64"} {
		for importPath, files := range stdLibPartialPackages {
			mode := packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles | packages.NeedSyntax
			loaded, err := packages.Load(stdLibLoadConfig(Options{goRoot: goRoot, targetPlatform: target}, mode, filepath.Join(goRoot, "src")), importPath)

			if err != nil || len(loaded) != 1 || len(loaded[0].Errors) > 0 {
				t.Fatalf("%s: loading %s: %v %v", target, importPath, err, loaded)
			}

			pkg := loaded[0]

			if len(pkg.Syntax) <= len(files) {
				t.Errorf("%s: %s has %d files before the cut, so there is nothing to drop and the entry can go", target, importPath, len(pkg.Syntax))
			}

			keepPartialPackageFiles(loaded)

			var parsed []string

			for _, file := range pkg.Syntax {
				parsed = append(parsed, pkg.Fset.PositionFor(file.Pos(), false).Filename)
			}

			for list, paths := range map[string][]string{"GoFiles": pkg.GoFiles, "CompiledGoFiles": pkg.CompiledGoFiles, "Syntax": parsed} {
				var names []string

				for _, path := range paths {
					names = append(names, filepath.Base(path))
				}

				slices.Sort(names)

				if !slices.Equal(names, files) {
					t.Errorf("%s: %s of %s is %v, want %v", target, list, importPath, names, files)
				}
			}
		}
	}
}
