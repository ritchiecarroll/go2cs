// testOptimize_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

// -test-optimize is the module rows' opt-in to an optimized test host, the twin of the standard library's
// GoOptimizedTestHosts (COORD 2026-12-20). client-go's transport tests drop a *tls.Config, collect, and count the TLS
// transport cache: built unoptimized, a spill slot of the test's frame keeps the config alive, and 7 tests fail; built
// optimized, all 146 pass, measured on linux/amd64 at 16358a5f47.

func TestTestOptimizeListParses(t *testing.T) {
	got, err := parseTestOptimizeList(" example.test/m/a=TestOne , example.test/m/b=TestTwo ")

	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 || got["example.test/m/a"] != "TestOne" || got["example.test/m/b"] != "TestTwo" {
		t.Fatalf("parsed %v, want the two entries", got)
	}

	if got, err := parseTestOptimizeList(""); err != nil || len(got) != 0 {
		t.Fatalf("an empty list parsed as %v, %v; want no entries and no error", got, err)
	}

	for _, bad := range []string{
		"example.test/m/a",     // no test
		"example.test/m/a=One", // not a test name
		"=TestOne",             // no package
		"example.test/m/a=TestOne,example.test/m/a=TestTwo",  // listed twice
		"example.test/m/a=TestOne,,example.test/m/b=TestTwo", // empty entry
	} {
		if _, err := parseTestOptimizeList(bad); err == nil {
			t.Errorf("parseTestOptimizeList(%q) accepted it; want an error", bad)
		}
	}
}

// The listed package's test project carries GoTestOptimize=true, which go.lib.symbols.targets reads before it sets
// Optimize=false for a test assembly; every other package's project is byte-for-byte what it was.
func TestTestOptimizeEmitsGoTestOptimizeForTheListedPackageOnly(t *testing.T) {
	dir := t.TempDir()
	options := Options{go2csPath: dir, testOptimize: map[string]string{"example.test/m/listed": "TestOne"}}
	const property = "<GoTestOptimize>true</GoTestOptimize>"

	for _, tc := range []struct {
		importPath string
		want       int
	}{
		{"example.test/m/listed", 1},
		{"example.test/m/other", 0},
	} {
		projectFile := filepath.Join(dir, strings.ReplaceAll(tc.importPath, "/", ".")+".tests.csproj")

		if err := writeTestProject(projectFile, "value", "go", tc.importPath, testProjectReference, nil, []string{"value_test.cs"}, nil, nil, options); err != nil {
			t.Fatal(err)
		}

		contents, err := os.ReadFile(projectFile)

		if err != nil {
			t.Fatal(err)
		}

		if got := strings.Count(string(contents), property); got != tc.want {
			t.Errorf("%s: %s appears %d times, want %d", tc.importPath, property, got, tc.want)
		}

		if err := assertWellFormedXml(string(contents)); err != nil {
			t.Errorf("%s: the test project is not well-formed XML: %v", tc.importPath, err)
		}
	}
}

// What the property must do is reach the build: an emitted module test project evaluates Optimize=true when listed and
// false when not (go.lib.symbols.targets), and an explicit GoTestOptimize=false keeps the A/B arm.
func TestTestOptimizeEvaluatesOptimized(t *testing.T) {
	if testing.Short() {
		t.Skip("evaluates MSBuild projects")
	}

	if _, err := exec.LookPath("dotnet"); err != nil {
		t.Skipf("the .NET SDK is not on PATH: %v", err)
	}

	src, err := filepath.Abs("..")

	if err != nil {
		t.Fatal(err)
	}

	// A module output root imports the symbols targets from its own Directory.Build.targets, the import
	// generateRecurseBuildFiles writes, since golib's buildTransitive never reaches a local project reference.
	dir := t.TempDir()
	targets := "<Project>\r\n  <Import Project=\"$(go2csPath)core/golib/buildTransitive/go.lib.symbols.targets\" />\r\n</Project>\r\n"

	if err := os.WriteFile(filepath.Join(dir, "Directory.Build.targets"), []byte(targets), 0644); err != nil {
		t.Fatal(err)
	}

	options := Options{go2csPath: src, testOptimize: map[string]string{"example.test/m/listed": "TestOne"}}

	for _, tc := range []struct {
		importPath string
		extra      []string
		want       string
	}{
		{"example.test/m/listed", nil, "true"},
		{"example.test/m/listed", []string{"-p:GoTestOptimize=false"}, "false"},
		{"example.test/m/other", nil, "false"},
	} {
		projectFile := filepath.Join(dir, strings.ReplaceAll(tc.importPath, "/", ".")+".tests.csproj")

		if err := writeTestProject(projectFile, "value", "go.example.test.m", tc.importPath, testProjectReference, nil, []string{"value_test.cs"}, nil, nil, options); err != nil {
			t.Fatal(err)
		}

		if got := evaluatedOptimize(t, projectFile, tc.extra...); !strings.EqualFold(got, tc.want) {
			t.Errorf("%s %v: Optimize is %q, want %s", tc.importPath, tc.extra, got, tc.want)
		}
	}
}

func optimizeAdmissionPackage(t *testing.T, sources map[string]string) []*packages.Package {
	t.Helper()

	fileSet := token.NewFileSet()
	var files []*ast.File

	for name, source := range sources {
		file, err := parser.ParseFile(fileSet, filepath.Join("pkg", name), source, parser.SkipObjectResolution)

		if err != nil {
			t.Fatal(err)
		}

		files = append(files, file)
	}

	return []*packages.Package{{PkgPath: "example.test/m/p", Fset: fileSet, Syntax: files}}
}

// The admission rule is the stdlib list's: the named test exists, and no _test.go file of the package reads caller
// lines, since optimizing such a host is the loss the unoptimized default prevents.
func TestTestOptimizeAdmission(t *testing.T) {
	const production = "package p\n\nimport \"runtime\"\n\nfunc where() int { _, _, line, _ := runtime.Caller(0); return line }\n"
	const clean = "package p\n\nimport \"testing\"\n\nfunc TestOne(t *testing.T) {}\n"

	if err := admitOptimizedTestHost("example.test/m/p", "TestOne", optimizeAdmissionPackage(t, map[string]string{
		"p.go": production, "p_test.go": clean,
	})); err != nil {
		t.Errorf("a package whose tests read no caller lines was refused: %v", err)
	}

	for _, tc := range []struct {
		name    string
		test    string
		sources map[string]string
		want    string
	}{
		{"missing test", "TestTwo", map[string]string{"p_test.go": clean}, "has no test TestTwo"},
		{"runtime.Caller in a test file", "TestOne", map[string]string{"p_test.go": clean,
			"q_test.go": "package p\n\nimport rt \"runtime\"\n\nfunc line() int { _, _, l, _ := rt.Caller(1); return l }\n"},
			"q_test.go:5"},
		{"expected line literal", "TestOne", map[string]string{"p_test.go": clean,
			"q_test.go": "package p\n\nconst want = \"q_test.go:12\"\n"},
			"expected line"},
		{"runtime.Callers in a test file", "TestOne", map[string]string{"p_test.go": clean,
			"q_test.go": "package p\n\nimport \"runtime\"\n\nfunc pcs() int { return runtime.Callers(1, make([]uintptr, 4)) }\n"},
			"runtime.Callers"},
		{"runtime.CallersFrames in a test file", "TestOne", map[string]string{"p_test.go": clean,
			"q_test.go": "package p\n\nimport \"runtime\"\n\nvar frames = runtime.CallersFrames(nil)\n"},
			"runtime.CallersFrames"},
	} {
		err := admitOptimizedTestHost("example.test/m/p", tc.test, optimizeAdmissionPackage(t, tc.sources))

		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: admitOptimizedTestHost = %v; want an error naming %q", tc.name, err, tc.want)
		}
	}
}

// The external test package's files are read too: a caller-line reader in package p_test refuses the entry, as one in
// package p does.
func TestTestOptimizeAdmissionReadsTheExternalTestPackage(t *testing.T) {
	const clean = "package p\n\nimport \"testing\"\n\nfunc TestOne(t *testing.T) {}\n"
	const reader = "package p_test\n\nimport \"runtime\"\n\nfunc line() int { _, _, l, _ := runtime.Caller(1); return l }\n"

	internal := optimizeAdmissionPackage(t, map[string]string{"p_test.go": clean})
	external := optimizeAdmissionPackage(t, map[string]string{"x_test.go": reader})

	if err := admitOptimizedTestHost("example.test/m/p", "TestOne", internal); err != nil {
		t.Fatalf("the internal variant alone was refused: %v", err)
	}

	err := admitOptimizedTestHost("example.test/m/p", "TestOne", append(internal, external...))

	if err == nil || !strings.Contains(err.Error(), "x_test.go:5") {
		t.Errorf("admitOptimizedTestHost = %v; want an error naming x_test.go:5, the external test package's reader", err)
	}
}

// An entry that no -tests conversion of the run reached, such as a mistyped import path, is named at the end of the run;
// none is named when no -tests conversion ran.
func TestTestOptimizeNamesAnEntryNoConversionReached(t *testing.T) {
	resetTestOptimizeReach(t)

	options := Options{testOptimize: map[string]string{"example.test/m/b": "TestB", "example.test/m/a": "TestA",
		"example.test/m/typo": "TestC"}}

	if got := unreachedTestOptimizeEntries(options); len(got) != 0 {
		t.Errorf("with no -tests conversion run, unreached = %v; want none", got)
	}

	noteTestConversion("example.test/m/a", options)
	noteTestConversion("example.test/m/unlisted", options)
	noteTestConversion("example.test/m/b", options)

	if got, want := unreachedTestOptimizeEntries(options), []string{"example.test/m/typo"}; !slices.Equal(got, want) {
		t.Errorf("unreached = %v; want %v", got, want)
	}
}

// The admission rule runs where a module's tests are converted (testConversion.go): driven through
// processTestConversion, a listed package whose external test package reads caller lines is refused by name, and a
// clean listed package converts, gains the property, and counts as reached, while a mistyped entry beside it does not.
func TestTestOptimizeAdmissionRunsInTheTestConversion(t *testing.T) {
	isolateConverterPathGlobals(t)
	resetTestOptimizeReach(t)

	const property = "<GoTestOptimize>true</GoTestOptimize>"
	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	for _, tc := range []struct {
		name    string
		extra   map[string]string
		refusal string
	}{
		{"clean", nil, ""},
		{"external reader", map[string]string{"widget/x_test.go": "package widget_test\n\nimport (\n\t\"runtime\"\n\t\"testing\"\n)\n\n" +
			"func TestWhere(t *testing.T) {\n\tif _, _, line, _ := runtime.Caller(0); line == 0 {\n\t\tt.Fatal(line)\n\t}\n}\n"},
			"x_test.go:9"},
	} {
		dir := t.TempDir()
		files := map[string]string{
			"go.mod":           "module example/optcall\n\ngo 1.23\n",
			"widget/widget.go": "package widget\n\nfunc Name() string { return \"widget\" }\n",
			"widget/widget_test.go": "package widget\n\nimport \"testing\"\n\n" +
				"func TestOne(t *testing.T) {\n\tif Name() != \"widget\" {\n\t\tt.Fatal(Name())\n\t}\n}\n",
		}

		for name, source := range tc.extra {
			files[name] = source
		}

		writeModuleFiles(t, dir, files)

		outputPath := t.TempDir()

		resetPackageState(&packages.Package{})
		packageNamespace = "go"

		options := Options{
			goRoot:              goRoot,
			indentSpaces:        4,
			preferVarDecl:       true,
			useChannelOperators: true,
			convertTests:        true,
			targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
			testOptimize:        map[string]string{"example/optcall/widget": "TestOne", "example/optcall/typo": "TestOne"},
		}

		err := processTestConversion(filepath.Join(dir, "widget"), outputPath, options)

		if tc.refusal != "" {
			if err == nil || !strings.Contains(err.Error(), "-test-optimize") || !strings.Contains(err.Error(), tc.refusal) {
				t.Errorf("%s: processTestConversion = %v; want the -test-optimize refusal naming %s", tc.name, err, tc.refusal)
			}

			continue
		}

		if err != nil {
			t.Fatalf("%s: processTestConversion: %v", tc.name, err)
		}

		projects, _ := filepath.Glob(filepath.Join(outputPath, "*.tests.csproj"))

		if len(projects) != 1 {
			t.Fatalf("%s: want one test project, got %v", tc.name, projects)
		}

		contents, err := os.ReadFile(projects[0])

		if err != nil {
			t.Fatal(err)
		}

		if got := strings.Count(string(contents), property); got != 1 {
			t.Errorf("%s: %s appears %d times in the test project, want 1", tc.name, property, got)
		}

		// The mistyped entry is named and the converted one is not: the conversion recorded its reach.
		if got, want := unreachedTestOptimizeEntries(options), []string{"example/optcall/typo"}; !slices.Equal(got, want) {
			t.Errorf("%s: unreached = %v after converting the listed package; want %v", tc.name, got, want)
		}
	}
}

// resetTestOptimizeReach empties the run's reach record for a test and restores it after.
func resetTestOptimizeReach(t *testing.T) {
	t.Helper()

	testOptimizeReach.Lock()
	ran, reached := testOptimizeReach.ran, testOptimizeReach.reached
	testOptimizeReach.ran, testOptimizeReach.reached = false, nil
	testOptimizeReach.Unlock()

	t.Cleanup(func() {
		testOptimizeReach.Lock()
		testOptimizeReach.ran, testOptimizeReach.reached = ran, reached
		testOptimizeReach.Unlock()
	})
}
