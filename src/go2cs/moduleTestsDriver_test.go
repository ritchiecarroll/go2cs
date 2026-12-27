// moduleTestsDriver_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"errors"
	"go/build"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
)

// TestTestClosureDiscoveryAddsNoOrderEdges guards the -tests -recurse driver's discovery load: a
// test-only DEPENDENCY (a module imported only from a _test.go file, which `./...` over the module never
// reaches) joins the convert-set, but ONLY with its own production imports. A test variant (`p [p.test]`
// shares p's PkgPath) never stands in for a production package, so a test's import does NOT become an
// ordering edge from the production package under test.
func TestTestClosureDiscoveryAddsNoOrderEdges(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: loads the fixture module via go/packages")
	}

	root := t.TempDir()
	moduleDir := writeJwtLikeModule(t, root, "1.23")

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "runtime"),
		recurseOutputRoot:   filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	const helper = "example.test/testkit"
	edges := map[string]string{
		"example.test/jwtlike":         "example.test/jwtlike/testutil", // its in-package test imports testutil
		"example.test/jwtlike/request": "example.test/testkit",          // its external test imports testkit
	}

	// CONTROL: without the test closure the helper is not in the convert-set at all, so the arm below
	// is not vacuous.
	plain := NewModuleConverter(options)

	if err := plain.ConvertModule(moduleDir); err != nil {
		t.Fatalf("ConvertModule without the test closure: %v", err)
	}

	if plain.graph.Contains(helper) {
		t.Fatalf("control: %s is in the production convert-set -- the fixture no longer isolates a test-only helper", helper)
	}

	options.recurseOutputRoot = filepath.Join(root, "out2")
	converter := NewModuleConverter(options)
	converter.includeTestClosure = true

	if err := converter.ConvertModule(moduleDir); err != nil {
		t.Fatalf("ConvertModule with the test closure: %v", err)
	}

	if !converter.graph.Contains(helper) {
		t.Fatalf("the test-only helper %s did not join the convert-set", helper)
	}

	// The synthesized test MAINS (`p.test`: Name main, ID == PkgPath, sources in the build cache) are
	// the go command's scaffolding, not packages of the module: none may join the convert-set.
	for path := range converter.graph.packages {
		if strings.HasSuffix(path, "/jwtlike.test") || strings.HasSuffix(path, "/request.test") {
			t.Errorf("the synthesized test main %s joined the convert-set", path)
		}
	}

	for from, testImport := range edges {
		if deps := converter.graph.packages[from].Dependencies; slices.Contains(deps, testImport) {
			t.Errorf("a test-only import became an ORDER edge %s -> %s (dependencies %v): a test variant stood in for production", from, testImport, deps)
		}
	}
}

// TestTestClosureDiscoveryAddsARecompiledHelper: a package only p's external test imports, and which imports p, is
// loaded as the recompiled copy `h [p.test]` alone when p also has an internal test, since `./...` passes over its
// testdata directory. It joins the
// convert-set, as every other package the tests need does; the external test package itself does not.
func TestTestClosureDiscoveryAddsARecompiledHelper(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: loads the fixture module via go/packages")
	}

	root := t.TempDir()
	moduleDir := filepath.Join(root, "app")
	writeModuleFile(t, filepath.Join(moduleDir, "go.mod"), "module example.test/recompiled\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(moduleDir, "p", "p.go"), "package p\n\nfunc P() int { return 1 }\n")
	writeModuleFile(t, filepath.Join(moduleDir, "p", "p_test.go"), "package p_test\n\nimport (\n\t\"testing\"\n\n\t\"example.test/recompiled/p/testdata/helper\"\n)\n\n"+
		"func TestP(t *testing.T) {\n\tif helper.Twice() != 2 {\n\t\tt.Fatal(helper.Twice())\n\t}\n}\n")
	writeModuleFile(t, filepath.Join(moduleDir, "p", "internal_test.go"), "package p\n\nimport \"testing\"\n\nfunc TestInternal(t *testing.T) {}\n")
	writeModuleFile(t, filepath.Join(moduleDir, "p", "testdata", "helper", "helper.go"),
		"package helper\n\nimport \"example.test/recompiled/p\"\n\nfunc Twice() int { return 2 * p.P() }\n")

	options := Options{goRoot: build.Default.GOROOT, goPath: build.Default.GOPATH, go2csPath: filepath.Join(root, "runtime"),
		recurseOutputRoot: filepath.Join(root, "out"), recurse: true, targetPlatform: runtime.GOOS + "/" + runtime.GOARCH, indentSpaces: 4}

	if options.goRoot == "" {
		options.goRoot = runtime.GOROOT()
	}

	build.Default.GOROOT = options.goRoot

	converter := NewModuleConverter(options)
	converter.includeTestClosure = true

	if err := converter.ConvertModule(moduleDir); err != nil {
		t.Fatalf("ConvertModule with the test closure: %v", err)
	}

	paths := make([]string, 0, len(converter.graph.packages))

	for path := range converter.graph.packages {
		paths = append(paths, path)
	}

	slices.Sort(paths)

	if want := []string{"example.test/recompiled/p", "example.test/recompiled/p/testdata/helper"}; !slices.Equal(paths, want) {
		t.Errorf("convert-set %v, want %v", paths, want)
	}
}

// TestAFolderNamedLikeATestPackageIsConverted: a folder may end in "_test" (issue 113). The package in it is converted
// like any other, imported or not, and so is a folder that holds only tests; a package's own external tests, whose path
// Go spells the same way, stay with their package.
func TestAFolderNamedLikeATestPackageIsConverted(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: loads the fixture module via go/packages")
	}

	root := t.TempDir()
	moduleDir := filepath.Join(root, "app")
	writeModuleFile(t, filepath.Join(moduleDir, "go.mod"), "module example.test/named\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(moduleDir, "main.go"), "package main\n\nimport lib \"example.test/named/lib_test\"\n\nfunc main() { println(lib.Hi()) }\n")
	writeModuleFile(t, filepath.Join(moduleDir, "main_test.go"), "package main_test\n\nimport \"testing\"\n\nfunc TestMain1(t *testing.T) {}\n")
	writeModuleFile(t, filepath.Join(moduleDir, "lib_test", "lib.go"), "package lib\n\nfunc Hi() string { return \"hi\" }\n")
	writeModuleFile(t, filepath.Join(moduleDir, "only_test", "x_test.go"), "package only_test\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {}\n")

	options := Options{goRoot: build.Default.GOROOT, goPath: build.Default.GOPATH, go2csPath: filepath.Join(root, "runtime"),
		recurseOutputRoot: filepath.Join(root, "out"), recurse: true, targetPlatform: runtime.GOOS + "/" + runtime.GOARCH, indentSpaces: 4}

	if options.goRoot == "" {
		options.goRoot = runtime.GOROOT()
	}

	build.Default.GOROOT = options.goRoot

	converter := NewModuleConverter(options)
	converter.includeTestClosure = true

	if err := converter.ConvertModule(moduleDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	paths := make([]string, 0, len(converter.graph.packages))

	for path := range converter.graph.packages {
		paths = append(paths, path)
	}

	slices.Sort(paths)

	if want := []string{"example.test/named", "example.test/named/lib_test", "example.test/named/only_test"}; !slices.Equal(paths, want) {
		t.Errorf("convert-set %v, want %v", paths, want)
	}
}

// A package that fails in -tests -recurse's phase A is named by the run and fails it, as `go test ./...` fails the
// build of every package that imports one it cannot compile (R-RECURSE-TESTCLOSURE-FAILED-EXIT, P6's arms A1-A6).
// Before, phase B named a failed package only when it had tests and re-converted it; an untested or third-party
// package that failed was never named, its tested importer converted against output that was not there, and with no
// tested importer the run exited 0. And a file dropped in phase A (GO2CS2008) was blamed on the first package phase B
// converted.

// testClosureFailureModule writes the fixture: a imports the untested b; c is an untested orphan; d is tested and
// imports nothing; e imports the third-party example.com/dep (a local replace). Every one converts as written. Each
// extra map adds or replaces files, named relative to the module directory (../out/... plants in the output root).
func testClosureFailureModule(t *testing.T, extra ...map[string]string) string {
	t.Helper()

	root := t.TempDir()
	app := filepath.Join(root, "app")
	writeModuleFile(t, filepath.Join(app, "go.mod"), "module example.com/rtc\n\ngo 1.23\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ../dep\n")
	writeModuleFile(t, filepath.Join(app, "a", "a.go"), "package a\n\nimport \"example.com/rtc/b\"\n\nfunc A() int { return b.B() }\n")
	writeModuleFile(t, filepath.Join(app, "a", "a_test.go"), "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tif A() != 1 {\n\t\tt.Fatal(A())\n\t}\n}\n")
	writeModuleFile(t, filepath.Join(app, "b", "b.go"), "package b\n\nfunc B() int { return 1 }\n")
	writeModuleFile(t, filepath.Join(app, "c", "c.go"), "package c\n\nfunc C() int { return 2 }\n")
	writeModuleFile(t, filepath.Join(app, "d", "d.go"), "package d\n\nfunc D() int { return 3 }\n")
	writeModuleFile(t, filepath.Join(app, "d", "d_test.go"), "package d\n\nimport \"testing\"\n\nfunc TestD(t *testing.T) {\n\tif D() != 3 {\n\t\tt.Fatal(D())\n\t}\n}\n")
	writeModuleFile(t, filepath.Join(app, "e", "e.go"), "package e\n\nimport \"example.com/dep\"\n\nfunc E() int { return dep.Dep() }\n")
	writeModuleFile(t, filepath.Join(app, "e", "e_test.go"), "package e\n\nimport \"testing\"\n\nfunc TestE(t *testing.T) {\n\tif E() != 4 {\n\t\tt.Fatal(E())\n\t}\n}\n")
	writeModuleFile(t, filepath.Join(root, "dep", "go.mod"), "module example.com/dep\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(root, "dep", "dep.go"), "package dep\n\nfunc Dep() int { return 4 }\n")

	for _, files := range extra {
		for name, content := range files {
			writeModuleFile(t, filepath.Join(app, filepath.FromSlash(name)), content)
		}
	}

	return app
}

// runTestClosureFailureModule runs -tests -recurse -test-action convert over the fixture.
func runTestClosureFailureModule(t *testing.T, app string) error {
	t.Helper()

	options := Options{
		goRoot:              build.Default.GOROOT,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(filepath.Dir(app), "out"),
		targetPlatform:      "linux/amd64",
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
		testAction:          "convert",
	}

	if options.goRoot == "" {
		options.goRoot = runtime.GOROOT()
	}

	build.Default.GOROOT = options.goRoot

	return runModuleTests(app, filepath.Join(filepath.Dir(app), "out"), options, "")
}

// checkTestClosureFailureError asserts err names every string in want, each on one line with the others in its
// group, and names none of the packages in clean as failed.
func checkTestClosureFailureError(t *testing.T, err error, want [][]string, clean []string) {
	t.Helper()

	if err == nil {
		t.Fatal("runModuleTests = nil: the run must fail and name the failed package")
	}

	var refusal *refusalError

	if errors.As(err, &refusal) {
		t.Errorf("a failed package is not a refusal: %v", err)
	}

	text := err.Error()
	lines := strings.Split(text, "\n")

	for _, group := range want {
		if !slices.ContainsFunc(lines, func(line string) bool {
			return !slices.ContainsFunc(group, func(part string) bool { return !strings.Contains(line, part) })
		}) {
			t.Errorf("no line names %q together:\n%s", group, text)
		}
	}

	for _, pkg := range clean {
		if strings.Contains(text, pkg+":") {
			t.Errorf("%s converted and must not be named as failed:\n%s", pkg, text)
		}
	}
}

// TestTestsRecurseNamesAPackageThatFailedInPhaseA fails one package in phase A, as a load failure would, and wants it
// named, and each tested package whose test closure imports it named as not converted, with the run failing.
func TestTestsRecurseNamesAPackageThatFailedInPhaseA(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	t.Cleanup(func() { convertPackageFaultHook = nil })

	t.Run("no fault", func(t *testing.T) {
		convertPackageFaultHook = nil

		if err := runTestClosureFailureModule(t, testClosureFailureModule(t)); err != nil {
			t.Fatalf("the fixture converts as written: %v", err)
		}
	})

	cases := []struct {
		name  string
		fault string
		want  [][]string
		clean []string
	}{
		{"untested package with a tested importer", "example.com/rtc/b",
			[][]string{{"example.com/rtc/b", "planted package fault"}, {"example.com/rtc/a: not converted", "example.com/rtc/b"}},
			[]string{"example.com/rtc/d", "example.com/rtc/e"}},
		{"untested package nothing imports", "example.com/rtc/c",
			[][]string{{"example.com/rtc/c", "planted package fault"}},
			[]string{"example.com/rtc/a", "example.com/rtc/d", "example.com/rtc/e"}},
		{"third-party package with a tested importer", "example.com/dep",
			[][]string{{"example.com/dep", "planted package fault"}, {"example.com/rtc/e: not converted", "example.com/dep"}},
			[]string{"example.com/rtc/a", "example.com/rtc/d"}},
		{"tested package", "example.com/rtc/d",
			[][]string{{"example.com/rtc/d: not converted", "planted package fault"}},
			[]string{"example.com/rtc/a", "example.com/rtc/e"}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fault := c.fault
			convertPackageFaultHook = func(pkgPath string) error {
				if pkgPath == fault {
					return errors.New("planted package fault")
				}

				return nil
			}

			checkTestClosureFailureError(t, runTestClosureFailureModule(t, testClosureFailureModule(t)), c.want, c.clean)
		})
	}

	// The reason is one line of the run's indented list, however many lines the failure's error has.
	t.Run("two-line failure", func(t *testing.T) {
		convertPackageFaultHook = func(pkgPath string) error {
			if pkgPath == "example.com/rtc/c" {
				return errors.New("planted package fault\nits second line")
			}

			return nil
		}

		checkTestClosureFailureError(t, runTestClosureFailureModule(t, testClosureFailureModule(t)),
			[][]string{{"example.com/rtc/c", "planted package fault", "its second line"}},
			[]string{"example.com/rtc/a", "example.com/rtc/d", "example.com/rtc/e"})
	})

	// A tested package is named for its own failure first, even when its test closure also imports a refused package.
	t.Run("tested package that fails and imports a refused one", func(t *testing.T) {
		convertPackageFaultHook = func(pkgPath string) error {
			if pkgPath == "example.com/rtc/d" {
				return errors.New("planted package fault")
			}

			return nil
		}

		app := testClosureFailureModule(t, map[string]string{
			"refused/refused.go": recurseRefusalFixture["refused/refused.go"],
			"d/d.go":             "package d\n\nimport \"example.com/rtc/refused\"\n\nvar _ refused.Node\n\nfunc D() int { return 3 }\n",
		})

		err := runTestClosureFailureModule(t, app)

		if err == nil {
			t.Fatal("runModuleTests = nil: the run must fail and name d")
		}

		if !slices.ContainsFunc(strings.Split(err.Error(), "\n"), func(line string) bool {
			return strings.Contains(line, "example.com/rtc/d: not converted: phase A did not convert it") && strings.Contains(line, "planted package fault")
		}) {
			t.Errorf("d is named for its own failure, not for the refused package it imports:\n%v", err)
		}
	})
}

// TestTestsRecurseAttributesAFileDroppedInPhaseA drops one file in phase A and wants it charged to the package that
// dropped it, once, rather than to the first package phase B converts.
func TestTestsRecurseAttributesAFileDroppedInPhaseA(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	takeDroppedFiles()
	t.Cleanup(func() { takeDroppedFiles(); visitFileFaultHook = nil })

	cases := []struct {
		name  string
		file  string
		want  [][]string
		clean []string
	}{
		{"untested package", "c.go",
			[][]string{{"example.com/rtc/c", diagnosticFileDropped, "c.go", "planted visitor fault"}},
			[]string{"example.com/rtc/a", "example.com/rtc/d", "example.com/rtc/e"}},
		{"tested package", "d.go",
			[][]string{{"example.com/rtc/d: not converted", diagnosticFileDropped, "d.go", "planted visitor fault"}},
			[]string{"example.com/rtc/a", "example.com/rtc/e"}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			file := c.file
			visitFileFaultHook = func(filePath string) {
				if filepath.Base(filePath) == file {
					panic("planted visitor fault")
				}
			}

			err := runTestClosureFailureModule(t, testClosureFailureModule(t))
			checkTestClosureFailureError(t, err, c.want, c.clean)

			if err != nil {
				if n := strings.Count(err.Error(), "/"+file); n != 1 {
					t.Errorf("the dropped file is named %d times, want once:\n%v", n, err)
				}
			}

			if left := takeDroppedFiles(); len(left) != 0 {
				t.Errorf("the run leaves %d dropped file(s) recorded for the next run", len(left))
			}
		})
	}

	// A dropped .cs.auto review sibling leaves every compiled source written: b's hand-owned b.cs is what builds. So b
	// is not named as not converted and a, which imports it, still converts; the run still fails on GO2CS2008, naming
	// the file as the review sibling. The fault fires once, in phase A.
	t.Run("hand-owned file's review sibling", func(t *testing.T) {
		var once sync.Once
		visitFileFaultHook = func(filePath string) {
			if filepath.Base(filePath) == "b.go" {
				once.Do(func() { panic("planted visitor fault") })
			}
		}

		app := testClosureFailureModule(t, map[string]string{
			"../out/src/example.com/rtc/b/b.cs": "[module: GoManualConversion]\nnamespace go;\n",
		})

		err := runTestClosureFailureModule(t, app)
		checkTestClosureFailureError(t, err, [][]string{{diagnosticFileDropped, "b.go", "review sibling was not written", "planted visitor fault"}},
			[]string{"example.com/rtc/a", "example.com/rtc/b", "example.com/rtc/d", "example.com/rtc/e"})

		if left := takeDroppedFiles(); len(left) != 0 {
			t.Errorf("the run leaves %d dropped file(s) recorded for the next run", len(left))
		}
	})
}

// TestTestProjectReferencesTheInlineArrayFamily: x/sys v0.47.0's windows package holds GUID's Data4 [8]byte inline
// (an array8<byte>, a member of the go.arrays family), and its own project references go.arrays. Its external tests
// read those fields, and their project, which sets DisableTransitiveProjectReferences, did not reference go.arrays:
// CS0012 x5, "array8<> is defined in an assembly that is not referenced". A test project references go.arrays when a
// project it references does, the package's own (lib) or another's (use's tests reach lib's GUID through use), and
// not otherwise (plain).
func TestTestProjectReferencesTheInlineArrayFamily(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	app := filepath.Join(root, "app")
	guid := "package lib\n\nimport \"unsafe\"\n\ntype GUID struct {\n\tData1 uint32\n\tData2 uint16\n\tData3 uint16\n\tData4 [8]byte\n}\n\n" +
		"func New() GUID { return GUID{Data1: 1, Data4: [8]byte{7}} }\n\n" +
		"// FromBytes converts a GUID whole through unsafe.Pointer, which admits it (inlineArrayAdmission.go).\n" +
		"func FromBytes(b *[16]byte) *GUID { return (*GUID)(unsafe.Pointer(b)) }\n"
	readsData4 := "\n\nfunc TestData4(t *testing.T) {\n\tif g := %s; g.Data4[0] != 7 {\n\t\tt.Fatal(g.Data4)\n\t}\n}\n"

	writeModuleFile(t, filepath.Join(app, "go.mod"), "module example.com/inl\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(app, "lib", "lib.go"), guid)
	writeModuleFile(t, filepath.Join(app, "lib", "lib_test.go"), "package lib_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/inl/lib\"\n)"+
		strings.Replace(readsData4, "%s", "lib.New()", 1))
	writeModuleFile(t, filepath.Join(app, "use", "use.go"), "package use\n\nimport \"example.com/inl/lib\"\n\nfunc Get() lib.GUID { return lib.New() }\n")
	writeModuleFile(t, filepath.Join(app, "use", "use_test.go"), "package use\n\nimport \"testing\""+strings.Replace(readsData4, "%s", "Get()", 1))
	writeModuleFile(t, filepath.Join(app, "plain", "plain.go"), "package plain\n\nfunc One() int { return 1 }\n")
	writeModuleFile(t, filepath.Join(app, "plain", "plain_test.go"), "package plain\n\nimport \"testing\"\n\nfunc TestOne(t *testing.T) {\n\tif One() != 1 {\n\t\tt.Fatal(One())\n\t}\n}\n")

	if err := runTestClosureFailureModule(t, app); err != nil {
		t.Fatalf("runModuleTests: %v", err)
	}

	const arrays = `<ProjectReference Include="$(go2csPath)core/go.arrays/go.arrays.csproj" />`
	out := filepath.Join(root, "out", "src", "example.com", "inl")

	read := func(pattern string) string {
		t.Helper()

		found, err := filepath.Glob(filepath.Join(out, pattern))
		if err != nil || len(found) != 1 {
			t.Fatalf("want one %s under %s, got %v (%v)", pattern, out, found, err)
		}

		body, err := os.ReadFile(found[0])
		if err != nil {
			t.Fatal(err)
		}

		return string(body)
	}

	// Vacuity: lib admits GUID, so its own project references the family; use and plain admit nothing.
	if !strings.Contains(read(filepath.Join("lib", "*.inl.lib.csproj")), arrays) {
		t.Fatal("fixture's lib project must reference go.arrays (GUID held inline)")
	}

	for _, pkg := range []string{"use", "plain"} {
		if strings.Contains(read(filepath.Join(pkg, "*.inl."+pkg+".csproj")), arrays) {
			t.Fatalf("fixture's %s project must not reference go.arrays", pkg)
		}
	}

	for _, pkg := range []string{"lib", "use"} {
		if !strings.Contains(read(filepath.Join(pkg, "*.tests.csproj")), arrays) {
			t.Errorf("%s's test project must reference go.arrays: its tests read GUID.Data4, a go.arrays member, and the "+
				"test project sees no transitive reference (CS0012)", pkg)
		}
	}

	if strings.Contains(read(filepath.Join("plain", "*.tests.csproj")), arrays) {
		t.Error("plain's test project must not reference go.arrays: nothing it references holds an array inline")
	}
}

// TestExternalTestCopiesAForeignInlineStructWhole: x/sys v0.47.0's windows tests pass a GUID by value to t.Fatalf,
// and the converted test called guid.ΔClone(), which GUID does not declare: its arrays are held inline, so a plain
// struct copy copies them (CS1061 x2). The external test variant admits nothing of its own, and with no admission it
// never read another package's record, so it took every foreign struct holding an array for one over array<T>. A
// struct the declaring package keeps over array<T> (Plain) is still cloned.
func TestExternalTestCopiesAForeignInlineStructWhole(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	app := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(app, "go.mod"), "module example.com/inc\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(app, "lib", "lib.go"), "package lib\n\nimport \"unsafe\"\n\n"+
		"type GUID struct {\n\tData1 uint32\n\tData4 [8]byte\n}\n\n"+
		"// Plain holds an array, and nothing converts it whole, so it stays over array<T>.\n"+
		"type Plain struct{ B [2]byte }\n\n"+
		"func FromBytes(b *[12]byte) *GUID { return (*GUID)(unsafe.Pointer(b)) }\n")
	writeModuleFile(t, filepath.Join(app, "lib", "lib_test.go"), "package lib_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/inc/lib\"\n)\n\n"+
		"func TestCopies(t *testing.T) {\n"+
		"\tg := lib.GUID{Data1: 1, Data4: [8]byte{7}}\n"+
		"\tp := lib.Plain{B: [2]byte{3}}\n"+
		"\tif g.Data4[0] != 7 || p.B[0] != 3 {\n"+
		"\t\tt.Fatalf(\"%v %v\", g, p)\n"+
		"\t}\n"+
		"}\n")

	if err := runTestClosureFailureModule(t, app); err != nil {
		t.Fatalf("runModuleTests: %v", err)
	}

	out := filepath.Join(root, "out", "src", "example.com", "inc", "lib")

	body, err := os.ReadFile(filepath.Join(out, "lib_test.cs"))
	if err != nil {
		t.Fatal(err)
	}

	test := string(body)

	// Vacuity: lib admits GUID and keeps Plain out, and the clone path is reached (Plain's copy is cloned).
	info, err := os.ReadFile(filepath.Join(out, "package_info.cs"))
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(info), `GoInlineArrayType("GUID")`) || strings.Contains(string(info), `GoInlineArrayType("Plain")`) {
		t.Fatalf("fixture's lib must admit GUID and only GUID:\n%s", info)
	}

	if !strings.Contains(test, "p.ΔClone()") {
		t.Fatalf("fixture must reach the clone path: Plain's copy into t.Fatalf is cloned:\n%s", test)
	}

	if strings.Contains(test, "g.ΔClone()") {
		t.Errorf("the external test clones GUID, whose arrays lib holds inline: a plain struct copy copies them, and GUID "+
			"declares no ΔClone (CS1061):\n%s", test)
	}
}

// TestForeignInlineArrayComparesWithALiteral: x/sys v0.47.0's windows tests compare `guid.Data4 == [8]byte{}`. Data4
// is an array8<byte>, the literal was spelled array<byte>, and the two have no == between them (CS0019). An array
// literal compared with an inline array is the member's constructor, as a literal stored into one already is; two
// inline arrays compare through the member's own operator. A switch on an inline array compares each case with its
// tag the same way.
func TestForeignInlineArrayComparesWithALiteral(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	app := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(app, "go.mod"), "module example.com/icmp\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(app, "lib", "lib.go"), "package lib\n\nimport \"unsafe\"\n\n"+
		"type GUID struct {\n\tData1 uint32\n\tData4 [8]byte\n}\n\n"+
		"func FromBytes(b *[12]byte) *GUID { return (*GUID)(unsafe.Pointer(b)) }\n")
	writeModuleFile(t, filepath.Join(app, "lib", "lib_test.go"), "package lib_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/icmp/lib\"\n)\n\n"+
		"func TestCompares(t *testing.T) {\n"+
		"\tg := lib.GUID{Data4: [8]byte{7}}\n"+
		"\tif g.Data4 == [8]byte{} || [8]byte{7} != g.Data4 {\n"+
		"\t\tt.Fatal(g.Data1)\n"+
		"\t}\n"+
		"}\n\n"+
		"func TestSwitches(t *testing.T) {\n"+
		"\tg := lib.GUID{Data4: [8]byte{7}}\n"+
		"\tswitch g.Data4 {\n"+
		"\tcase [8]byte{1}:\n"+
		"\t\tt.Fatal(1)\n"+
		"\tcase [8]byte{2, 3}:\n"+
		"\t\tt.Fatal(2)\n"+
		"\t}\n"+
		"}\n")

	if err := runTestClosureFailureModule(t, app); err != nil {
		t.Fatalf("runModuleTests: %v", err)
	}

	body, err := os.ReadFile(filepath.Join(root, "out", "src", "example.com", "icmp", "lib", "lib_test.cs"))
	if err != nil {
		t.Fatal(err)
	}

	test := string(body)

	// Vacuity: the struct literal's own Data4 is spelled as the member, so the external test reads lib's record.
	if !strings.Contains(test, "new array8<byte>(7)") {
		t.Fatalf("fixture's GUID literal must spell Data4 as lib holds it:\n%s", test)
	}

	// A switch on an inline array compares each case with the tag, so an array literal case is the member too.
	for _, want := range []string{"g.Data4 == new array8<byte>()", "new array8<byte>(7) != g.Data4",
		"new array8<byte>(1)", "new array8<byte>(2, 3)"} {
		if !strings.Contains(test, want) {
			t.Errorf("want %q: an array literal compared with an inline array is the member's constructor, or C# has "+
				"no == between array8<byte> and array<byte> (CS0019):\n%s", want, test)
		}
	}
}
