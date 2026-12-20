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
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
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
	} {
		err := admitOptimizedTestHost("example.test/m/p", tc.test, optimizeAdmissionPackage(t, tc.sources))

		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: admitOptimizedTestHost = %v; want an error naming %q", tc.name, err, tc.want)
		}
	}
}
