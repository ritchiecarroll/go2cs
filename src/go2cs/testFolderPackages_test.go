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

	"golang.org/x/tools/go/packages"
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

// TestAPackageNamedLikeATestPackageIsReadWhole converts a module with a `package fake_test` in a folder of that name and a
// `package named_test` in a folder named. The first was declared in go.example.test.app.fake_test and named without that
// segment by whoever embeds its type (CS0234); reflection gave the types of the second the path app/named_test.
func TestAPackageNamedLikeATestPackageIsReadWhole(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds the converter and converts a module with its tests")
	}

	root := t.TempDir()
	moduleDir := filepath.Join(root, "app")
	outRoot := filepath.Join(root, "out")

	// The production file sorts before the test file: go list takes a folder's name from the first file it reads, and
	// refuses such a package the other way round.
	for path, source := range map[string]string{
		"go.mod": "module example.test/app\n\ngo 1.23\n",
		"main.go": "package main\n\nimport (\n\t\"example.test/app/fake_test\"\n\tnamed_test \"example.test/app/named\"\n)\n\n" +
			"type holder struct {\n\tfake_test.Fake\n\tnamed_test.Tag\n}\n\nfunc main() { println(holder{}.N, holder{}.S) }\n",
		"fake_test/f.go": "package fake_test\n\ntype Fake struct{ N int }\n",
		"fake_test/in_test.go": "package fake_test\n\nimport \"testing\"\n\nvar a = b + 1\nvar b = two()\n\nfunc two() int { return 2 }\n\n" +
			"func TestIn(t *testing.T) {\n\tif a != 3 {\n\t\tt.Fatal(a)\n\t}\n}\n",
		"named/a.go":       "package named_test\n\ntype Tag struct{ S string }\n",
		"named/in_test.go": "package named_test\n\nimport \"testing\"\n\nfunc TestIn(t *testing.T) {}\n",
	} {
		writeModuleFile(t, filepath.Join(moduleDir, filepath.FromSlash(path)), source)
	}

	output, err := runTestsRecurse(t, moduleDir, outRoot)

	if err != nil {
		t.Fatalf("converting the module: %v\n%s", err, output)
	}

	emitted := func(path string) string {
		content, err := os.ReadFile(filepath.Join(outRoot, "src", "example.test", "app", filepath.FromSlash(path)))

		if err != nil {
			t.Fatalf("not converted: %v\n%s", err, output)
		}

		return strings.ReplaceAll(string(content), "\r\n", "\n")
	}

	for _, want := range []struct{ path, text string }{
		{"fake_test/package_info.cs", "\nnamespace go.example.test.app;\n"},
		{"fake_test/package_info.cs", `[GoPackage("fake_test", ImportPath = "example.test/app/fake_test")]`},
		{"named/package_info.cs", "\nnamespace go.example.test.app.named;\n"},
		{"named/package_info.cs", `[GoPackage("named_test", ImportPath = "example.test/app/named")]`},
		{"main.cs", "example.test.app.fake_test_package"},
		{"main.cs", "example.test.app.named.named_test_package"},
	} {
		if content := emitted(want.path); !strings.Contains(content, want.text) {
			t.Errorf("want %q in %s:\n%s", want.text, want.path, content)
		}
	}

	// The package's own test files are its internal tests, so their initializers are the internal half's.
	emitted("fake_test/package_init_internal_test.cs")

	if strings.Contains(output, "writing a fresh one from the template") {
		t.Errorf("a package did not know its own package_info.cs:\n%s", output)
	}
}

// TestPackageInfoOfAFolderNamedLikeATestPackage is the ownership rule on the stamps themselves: the path of a package's
// own class is compared whole, and only an external test class's path is read without its _test.
func TestPackageInfoOfAFolderNamedLikeATestPackage(t *testing.T) {
	isolateConverterPathGlobals(t)

	const (
		pairStamp     = `[GoPackage("pair", ImportPath = "example.test/app/pair")]`
		folderStamp   = `[GoPackage("pair", ImportPath = "example.test/app/pair_test")]`
		externalStamp = `[GoPackage("pair_test", ImportPath = "example.test/app/pair_test")]`
		namedStamp    = `[GoPackage("pair_test", ImportPath = "example.test/app/pair")]`
	)

	for _, row := range []struct {
		name, path, packageName, stamp string
		external, want                 bool
	}{
		{"pair's own", "example.test/app/pair", "pair", pairStamp, false, true},
		{"pair, the folder's", "example.test/app/pair", "pair", folderStamp, false, false},
		{"pair, its external test's", "example.test/app/pair", "pair", externalStamp, false, true},
		{"the external test, pair's", "example.test/app/pair_test", "pair_test", pairStamp, true, true},
		{"the external test, its own", "example.test/app/pair_test", "pair_test", externalStamp, true, true},
		{"the folder's own", "example.test/app/pair_test", "pair", folderStamp, false, true},
		{"the folder, pair's", "example.test/app/pair_test", "pair", pairStamp, false, false},
		{"a package pair_test of folder pair_test, its own", "example.test/app/pair_test", "pair_test", externalStamp, false, true},
		{"a package pair_test of folder pair_test, pair's", "example.test/app/pair_test", "pair_test", pairStamp, false, false},
		{"a package pair_test of folder pair, its own", "example.test/app/pair", "pair_test", namedStamp, false, true},
	} {
		currentPackagePath, packageName, currentPackageIsExternalTest = row.path, row.packageName, row.external

		if _, adopted := packageInfoBelongsHere([]string{row.stamp}); adopted != row.want {
			t.Errorf("%s: adopted %v, want %v", row.name, adopted, row.want)
		}
	}
}

// TestGoPathOfAPackageNamedLikeATestPackage: the Go path that a package's class is stamped with, for each class a
// conversion writes. A package's own name may end in _test, with its folder or alone.
func TestGoPathOfAPackageNamedLikeATestPackage(t *testing.T) {
	isolateConverterPathGlobals(t)

	for _, row := range []struct {
		path, packageName string
		external          bool
		class, name, want string
	}{
		{"app/named", "named_test", false, "named_test_package", "named_test", "app/named"},
		{"app/named", "named_test", false, "named_test_internal_test_package", "named_test", "app/named"},
		{"app/named_test", "named_test_test", true, "named_test_test_package", "named_test_test", "app/named_test"},
		{"app/named_test", "named_test_test", true, "named_test_package", "named_test", "app/named"},
		{"app/fake_test", "fake_test", false, "fake_test_package", "fake_test", "app/fake_test"},
		{"app/fake_test", "fake_test", false, "fake_test_internal_test_package", "fake_test", "app/fake_test"},
		{"app/fake_test_test", "fake_test_test", true, "fake_test_test_package", "fake_test_test", "app/fake_test_test"},
		{"app/pair_test", "pair_test", true, "pair_test_package", "pair_test", "app/pair_test"},
		{"app/pair_test", "pair_test", true, "pair_package", "pair", "app/pair"},
	} {
		currentPackagePath, packageName, currentPackageIsExternalTest = row.path, row.packageName, row.external

		if got := goPackageImportPathFor(row.class, row.name); got != row.want {
			t.Errorf("%s in package %s of %s (external test %v) = %q, want %q", row.class, row.packageName, row.path, row.external, got, row.want)
		}
	}
}

// TestAnExternalTestPackageIsKnownByItsID: go list's ID names the package that an external test package tests.
func TestAnExternalTestPackageIsKnownByItsID(t *testing.T) {
	for _, row := range []struct {
		id, path string
		want     bool
	}{
		{"app/pair_test [app/pair.test]", "app/pair_test", true},
		{"app/pair_test", "app/pair_test", false},                      // the folder pair_test's own package
		{"app/pair_test [app/pair_test.test]", "app/pair_test", false}, // with its internal tests
		{"app/pair_test [app/other.test]", "app/pair_test", false},     // built again for another package's tests
		{"app/pair [app/pair.test]", "app/pair", false},
	} {
		if got := isExternalTestPackage(&packages.Package{ID: row.id, PkgPath: row.path}); got != row.want {
			t.Errorf("%s: external test %v, want %v", row.id, got, row.want)
		}
	}
}

// TestTestedPackagePath: an external test package shares its production package's assembly, and a package whose folder
// or whose own name ends in _test shares nobody's.
func TestTestedPackagePath(t *testing.T) {
	isolateConverterPathGlobals(t)

	pair := types.NewPackage("example.test/app/pair", "pair")
	external := types.NewPackage("example.test/app/pair_test", "pair_test")
	folder := types.NewPackage("example.test/app/pair_test", "pair")
	currentPackagePath, currentPackageIsExternalTest = external.Path(), true

	for _, row := range []struct {
		pkg  *types.Package
		want string
	}{{pair, pair.Path()}, {external, pair.Path()}} {
		if got := testedPackagePath(row.pkg); got != row.want {
			t.Errorf("testedPackagePath(%s, package %s) = %s, want %s", row.pkg.Path(), row.pkg.Name(), got, row.want)
		}
	}

	if !sameAssembly(pair, external) || !sameAssembly(external, pair) {
		t.Error("an external test package is not of its production package's assembly")
	}

	currentPackageIsExternalTest = false

	for _, pkg := range []*types.Package{folder, external} {
		if got := testedPackagePath(pkg); got != pkg.Path() {
			t.Errorf("testedPackagePath(%s, package %s) = %s for an ordinary package", pkg.Path(), pkg.Name(), got)
		}
	}

	if sameAssembly(pair, folder) || sameAssembly(folder, pair) {
		t.Error("a package in a folder named pair_test is taken for part of pair's assembly")
	}
}
