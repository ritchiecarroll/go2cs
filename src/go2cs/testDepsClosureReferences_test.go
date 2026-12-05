// testDepsClosureReferences_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

// go-sql-driver/mysql v1.10.0's own tests (lane H, 2026-12-05): mysql.tests failed CS0012 x3 on `var d net.Dialer`,
// "'syscall_package.RawConn' is defined in an assembly that is not referenced". Binding the construction of
// net.Dialer loads its members, and its Control and ControlContext fields name syscall.RawConn. No mysql test imports
// syscall, and the test project sets DisableTransitiveProjectReferences, so its compile view held only the direct
// imports. An explicit heap<net.Dialer> did not help (the error moved onto `new net.Dialer()`); adding core/syscall
// cleared it with no CS0576.
//
// Ruled remedy: the test project references every package in the test packages' full dependency closure (the
// closure `go list -deps` reports and Go links), not only the imports. The setting stays on, so the list stays
// explicit and owned by the converter: a production project in the test build graph still cannot read the test
// project's project.assets.json (MSB4006), and the converter's import-alias renames are already computed against
// the transitive closure, so the collision the setting was introduced for (B2b, CS0576) has no new view to meet.

import (
	"go/build"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

func TestTestProjectReferencesTheDependencyClosure(t *testing.T) {
	isolateConverterPathGlobals(t)

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":           "module example/dialclosure\n\ngo 1.23\n",
		"widget/widget.go": "package widget\n\nfunc Name() string { return \"widget\" }\n",
		"widget/widget_test.go": "package widget\n\nimport (\n\t\"net\"\n\t\"testing\"\n)\n\n" +
			"func TestDialer(t *testing.T) {\n" +
			"\tvar d net.Dialer\n" +
			"\tif d.Timeout != 0 || Name() != \"widget\" {\n" +
			"\t\tt.Fatal(d.Timeout)\n" +
			"\t}\n" +
			"}\n",
	})

	inputPath := filepath.Join(dir, "widget")

	loaded, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: inputPath, Tests: true}, ".")
	if err != nil {
		t.Fatal(err)
	}

	production := findProductionPackage(loaded, inputPath)
	if production == nil {
		t.Fatal("production package was not loaded")
	}

	internal, external := findTestVariants(loaded, production)

	// Vacuity: no test file imports syscall, so only the closure can name it, and net's closure does reach it.
	for _, variant := range []*packages.Package{internal, external} {
		if variant == nil {
			continue
		}

		if _, imports := variant.Imports["syscall"]; imports {
			t.Fatalf("fixture must not import syscall directly (%s)", variant.ID)
		}
	}

	if !dependencyClosureContains(production, internal, external, "syscall") {
		t.Fatal("fixture's dependency closure must reach syscall through net")
	}

	outputPath := t.TempDir()

	resetPackageState(&packages.Package{})
	packageNamespace = "go"

	goRoot := build.Default.GOROOT
	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
		convertTests:        true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
	}

	if err := processTestConversion(inputPath, outputPath, options); err != nil {
		t.Fatalf("processTestConversion: %v", err)
	}

	projects, err := filepath.Glob(filepath.Join(outputPath, "*.tests.csproj"))
	if err != nil || len(projects) != 1 {
		t.Fatalf("want one test project in the output, got %v (%v)", projects, err)
	}

	body, err := os.ReadFile(projects[0])
	if err != nil {
		t.Fatal(err)
	}

	var references []string

	for _, line := range strings.Split(string(body), "\n") {
		if strings.Contains(line, "<ProjectReference ") {
			references = append(references, strings.TrimSpace(line))
		}
	}

	t.Logf("%s references: %v", filepath.Base(projects[0]), references)

	// Positive control: the directly imported package is referenced, so the list above is the real one.
	if !containsReferenceTo(references, "core/net/net.csproj") {
		t.Fatalf("%s must reference its direct import net: %v", filepath.Base(projects[0]), references)
	}

	if !containsReferenceTo(references, "core/syscall/syscall.csproj") {
		t.Errorf("the test project must reference syscall, which net.Dialer's fields name (syscall.RawConn) and which "+
			"the tests reach only through net's dependency closure; without it the build is CS0012: %v", references)
	}

	// The setting that keeps the list explicit stays on.
	if !strings.Contains(string(body), "<DisableTransitiveProjectReferences>true</DisableTransitiveProjectReferences>") {
		t.Error("the test project must keep DisableTransitiveProjectReferences=true")
	}

	resetPackageState(&packages.Package{})
}

// dependencyClosureContains reports whether importPath is in the union of the packages' transitive import graphs.
func dependencyClosureContains(production, internal, external *packages.Package, importPath string) bool {
	seen := map[string]bool{}

	var walk func(p *packages.Package) bool

	walk = func(p *packages.Package) bool {
		for path, imported := range p.Imports {
			if path == importPath {
				return true
			}

			if seen[path] {
				continue
			}

			seen[path] = true

			if walk(imported) {
				return true
			}
		}

		return false
	}

	for _, p := range []*packages.Package{production, internal, external} {
		if p != nil && walk(p) {
			return true
		}
	}

	return false
}
