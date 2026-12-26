// testFolderPackages_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Issue #113: Go ends an external test package's path in _test, and a folder may end in _test too. Such a folder holds
// a package of its own (client-go's kubernetes_test), and go2cs left it out of a module's conversion without a word.

// TestAFolderNamedLikeATestPackageIsConverted converts a module with four such folders: one that production imports, one
// that holds only tests, one beside a package of the same name, and a helper that only an external test imports and
// that go/packages lists as a recompiled copy alone. A dependency has a fifth.
func TestAFolderNamedLikeATestPackageIsConverted(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds the converter and converts a module with its tests")
	}

	root := t.TempDir()
	moduleDir := filepath.Join(root, "app")
	outRoot := filepath.Join(root, "out")

	for path, source := range map[string]string{
		"dep/go.mod":         "module example.test/dep\n\ngo 1.23\n",
		"dep/util_test/u.go": "package util\n\nfunc Two() int { return 2 }\n",
		"app/go.mod": "module example.test/app\n\ngo 1.23\n\nrequire example.test/dep v0.0.0\n\n" +
			"replace example.test/dep => ../dep\n",
		"app/main.go": "package main\n\nimport (\n\t\"example.test/app/fixtures_test\"\n\t\"example.test/app/pair\"\n" +
			"\tother \"example.test/app/pair_test\"\n\t\"example.test/dep/util_test\"\n)\n\n" +
			"func main() { println(fixtures.Name(), util.Two(), pair.New(1).N, other.New(1).N) }\n",
		"app/fixtures_test/f.go":     "package fixtures\n\nfunc Name() string { return \"f\" }\n",
		"app/only_test/only_test.go": "package only_test\n\nimport \"testing\"\n\nfunc TestOnly(t *testing.T) {}\n",
		"app/pair/p.go":              "package pair\n\ntype Box struct{ N int }\n\nfunc New(n int) Box { return Box{n} }\n",
		"app/pair/in_test.go":        "package pair\n\nimport \"testing\"\n\nfunc TestIn(t *testing.T) {}\n",
		"app/pair/ex_test.go": "package pair_test\n\nimport (\n\t\"testing\"\n\n\t\"example.test/app/pair/testdata/help_test\"\n)\n\n" +
			"func TestHelp(t *testing.T) {\n\tif help.Seven().N != 7 {\n\t\tt.Fatal()\n\t}\n}\n",
		"app/pair/testdata/help_test/h.go": "package help\n\nimport \"example.test/app/pair\"\n\nfunc Seven() pair.Box { return pair.New(7) }\n",
		"app/pair_test/p.go":               "package pair\n\ntype Box struct{ N int }\n\nfunc New(n int) Box { return Box{n * 10} }\n",
		"app/pair_test/in_test.go":         "package pair\n\nimport \"testing\"\n\nfunc TestIn(t *testing.T) {}\n",
	} {
		writeModuleFile(t, filepath.Join(root, filepath.FromSlash(path)), source)
	}

	output, err := runTestsRecurse(t, moduleDir, outRoot)

	if err != nil {
		t.Fatalf("converting the module: %v\n%s", err, output)
	}

	for _, project := range []string{
		"src/example.test/app/fixtures_test/example.test.app.fixtures_test.csproj",
		"src/example.test/app/only_test/example.test.app.only_test.tests.csproj",
		"src/example.test/app/pair/example.test.app.pair.tests.csproj",
		"src/example.test/app/pair_test/example.test.app.pair_test.csproj",
		"src/example.test/app/pair_test/example.test.app.pair_test.tests.csproj",
		"src/example.test/app/pair/testdata/help_test/example.test.app.pair.testdata.help_test.csproj",
		"pkg/example.test/dep/util_test/example.test.dep.util_test.csproj",
	} {
		if _, err := os.Stat(filepath.Join(outRoot, filepath.FromSlash(project))); err != nil {
			t.Errorf("not converted: %s", project)
		}
	}

	// The second pass over pair_test reads the package_info.cs that the first one wrote, stamped with its own path.
	if strings.Contains(output, "writing a fresh one from the template") {
		t.Errorf("a package did not know its own package_info.cs:\n%s", output)
	}

	if t.Failed() {
		t.Log(output)
	}
}

// TestPackageInfoOfAFolderNamedLikeATestPackage is the ownership rule on the stamps themselves: the path of a package's
// own class is compared whole, and only an external test class's path is read without its _test.
func TestPackageInfoOfAFolderNamedLikeATestPackage(t *testing.T) {
	savedPath, savedName := currentPackagePath, packageName
	t.Cleanup(func() { currentPackagePath, packageName = savedPath, savedName })

	const (
		pairStamp     = `[GoPackage("pair", ImportPath = "example.test/app/pair")]`
		folderStamp   = `[GoPackage("pair", ImportPath = "example.test/app/pair_test")]`
		externalStamp = `[GoPackage("pair_test", ImportPath = "example.test/app/pair_test")]`
	)

	for _, row := range []struct {
		name, path, packageName, stamp string
		want                           bool
	}{
		{"pair's own", "example.test/app/pair", "pair", pairStamp, true},
		{"pair, the folder's", "example.test/app/pair", "pair", folderStamp, false},
		{"pair, its external test's", "example.test/app/pair", "pair", externalStamp, true},
		{"the external test, pair's", "example.test/app/pair_test", "pair_test", pairStamp, true},
		{"the external test, its own", "example.test/app/pair_test", "pair_test", externalStamp, true},
		{"the folder's own", "example.test/app/pair_test", "pair", folderStamp, true},
		{"the folder, pair's", "example.test/app/pair_test", "pair", pairStamp, false},
	} {
		currentPackagePath, packageName = row.path, row.packageName

		if _, adopted := packageInfoBelongsHere([]string{row.stamp}); adopted != row.want {
			t.Errorf("%s: adopted %v, want %v", row.name, adopted, row.want)
		}
	}
}

// TestTestedPackagePathReadsTheName: an external test package shares its production package's assembly, and a package
// whose folder ends in _test shares nobody's.
func TestTestedPackagePathReadsTheName(t *testing.T) {
	pair := types.NewPackage("example.test/app/pair", "pair")
	external := types.NewPackage("example.test/app/pair_test", "pair_test")
	folder := types.NewPackage("example.test/app/pair_test", "pair")

	for _, row := range []struct {
		pkg  *types.Package
		want string
	}{{pair, pair.Path()}, {external, pair.Path()}, {folder, folder.Path()}} {
		if got := testedPackagePath(row.pkg); got != row.want {
			t.Errorf("testedPackagePath(%s, package %s) = %s, want %s", row.pkg.Path(), row.pkg.Name(), got, row.want)
		}
	}

	if !sameAssembly(pair, external) || !sameAssembly(external, pair) {
		t.Error("an external test package is not of its production package's assembly")
	}

	if sameAssembly(pair, folder) || sameAssembly(folder, pair) {
		t.Error("a package in a folder named pair_test is taken for part of pair's assembly")
	}
}
