// markedSubPackageReference_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/build"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// A package importing a sub-package of its OWN module, when that module's path carries the go2cs/
// repository marker, must reference the project the sub-package actually emits -- from whatever
// directory the converter runs. Run from inside the module, go/build resolves the import and the
// reference was named from the untrimmed path (go2cs.X.lib.csproj); run from outside, the module-aware
// fallback names it through getProjectName (X.lib.csproj), which is also what the sub-package's own
// conversion writes. The behavioral runner converts from inside, so a row of this shape failed restore
// there (MSB4025) while a hand conversion from elsewhere looked correct.
func TestMarkedSubPackageReferenceIgnoresTheWorkingDirectory(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "lib")

	files := map[string]string{
		"go.mod":     "module go2cs/MarkedCwd\n\ngo 1.23\n",
		"main.go":    "package main\n\nimport \"go2cs/MarkedCwd/lib\"\n\nfunc main() { _ = lib.F() }\n",
		"lib/lib.go": "package lib\n\nfunc F() int { return 1 }\n",
	}

	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))

		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{goRoot: goRoot, goPath: build.Default.GOPATH, targetPlatform: runtime.GOOS + "/" + runtime.GOARCH}

	libProjectName, _ := getProjectName(libDir, options)
	want := projectFileBaseName(libProjectName) + ".csproj"

	if want != "MarkedCwd.lib.csproj" {
		t.Fatalf("the sub-package's own project is %q; this guard expects the marker elided", want)
	}

	const importPath = "go2cs/MarkedCwd/lib"

	previous := importPackageDirs
	t.Cleanup(func() { importPackageDirs = previous })
	importPackageDirs = map[string]importedPackageMeta{importPath: {Dir: libDir, Name: "lib"}}

	for _, arm := range []struct{ name, dir string }{
		{"inside the module", root},
		{"outside the module", t.TempDir()},
	} {
		t.Run(arm.name, func(t *testing.T) {
			t.Chdir(arm.dir)

			info := getImportPackageInfo([]string{importPath}, options)[importPath]

			if info.Err != nil {
				t.Fatalf("getImportPackageInfo(%q): %v", importPath, info.Err)
			}

			if got := filepath.Base(filepath.FromSlash(info.ProjectReference)); got != want {
				t.Errorf("ProjectReference = %q (base %q), want base %q", info.ProjectReference, got, want)
			}
		})
	}
}
