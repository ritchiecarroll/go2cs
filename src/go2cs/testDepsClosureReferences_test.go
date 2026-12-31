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
	"slices"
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

// k8s.io/api's tests (P4, 2026-12-27, J475): the module requires golang.org/x/net, and net/http imports the standard
// library's own copy of golang.org/x/net/http2/hpack by the same path. Go links both. The closure was a set of import paths,
// so the test project named the module's package alone, and the test program ended at its start with a
// FileNotFoundException for go.vendor.golang.org.x.net.http2.hpack.
func TestDependencyClosureNamesBothPackagesOfOneImportPath(t *testing.T) {
	const hpack, idna = "golang.org/x/net/http2/hpack", "golang.org/x/net/idna"

	leaf := func(path string) *packages.Package { return &packages.Package{PkgPath: path} }

	// Each of the two hpacks imports something of its own, so a walk that stops at the second one shows.
	moduleHpack := &packages.Package{PkgPath: hpack, Imports: map[string]*packages.Package{"module/only": leaf("module/only")}}
	vendoredHpack := &packages.Package{PkgPath: "vendor/" + hpack, Imports: map[string]*packages.Package{"vendored/only": leaf("vendored/only")}}
	http := &packages.Package{PkgPath: "net/http", Imports: map[string]*packages.Package{hpack: vendoredHpack, idna: leaf("vendor/" + idna)}}

	for _, c := range []struct {
		name    string
		imports map[string]*packages.Package
		want    []string
	}{
		{"both", map[string]*packages.Package{"net/http": http, hpack: moduleHpack},
			[]string{hpack, idna, "module/only", "net/http", "vendor/" + hpack, "vendored/only"}},
		{"the standard library's alone", map[string]*packages.Package{"net/http": http},
			[]string{hpack, idna, "net/http", "vendored/only"}},
		{"the module's alone", map[string]*packages.Package{hpack: moduleHpack}, []string{hpack, "module/only"}},
	} {
		if got := testDependencyClosureImports([]*packages.Package{{PkgPath: "example/p", Imports: c.imports}}, "example/p"); !slices.Equal(got, c.want) {
			t.Errorf("%s: the closure is %v, want %v", c.name, got, c.want)
		}
	}

	// The module's hpack under test: the test project references it by itself, and the standard library's from here.
	http.Imports["golang.org/x/net/http/httpguts"] = leaf("vendor/golang.org/x/net/http/httpguts")
	got := testDependencyClosureImports([]*packages.Package{{PkgPath: hpack, Imports: map[string]*packages.Package{"net/http": http}}}, hpack)

	if want := []string{"golang.org/x/net/http/httpguts", idna, "net/http", "vendor/" + hpack, "vendored/only"}; !slices.Equal(got, want) {
		t.Errorf("under test: the closure is %v, want %v", got, want)
	}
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

// cobra v1.10.2's cobra/doc under the closure (lane H's measurement table, 2026-12-05): the test host failed CS0234,
// "'testing_runtime' does not exist in the namespace 'go.go'". cobra/doc's PRODUCTION imports go.yaml.in/yaml/v3,
// whose namespace is go.go.yaml.@in.yaml, so referencing it makes `go.go` a member of `go`, and the host's
// `using go.testing_runtime;` (emitted inside `namespace go.github.com.spf13.cobra;`) bound its leading `go` there.
// The test sources were already rooted (`global::go.…`); the host's gate read package state that no longer described
// the test variants when it was written. It is now rooted from the dependency closure the project references.
func TestDependencyClosureShadowsRoot(t *testing.T) {
	for _, c := range []struct {
		closure []string
		want    bool
	}{
		{[]string{"go.yaml.in/yaml/v3", "fmt"}, true}, // a module whose first host label is `go`
		{[]string{"go/format", "fmt"}, true},          // a go/* standard-library package
		{[]string{"net", "syscall", "github.com/spf13/pflag"}, false},
		{[]string{"golang.org/x/sync/errgroup"}, false}, // `golang` is not `go`
		{nil, false},
	} {
		if got := dependencyClosureShadowsRoot(c.closure); got != c.want {
			t.Errorf("dependencyClosureShadowsRoot(%v) = %v, want %v", c.closure, got, c.want)
		}
	}
}

func TestTestHostRootsItsRuntimeUsingWhenTheClosureShadowsRoot(t *testing.T) {
	isolateConverterPathGlobals(t)
	resetPackageState(&packages.Package{})
	packageNamespace = "go.github.com.spf13.cobra"

	for _, shadowed := range []bool{false, true} {
		dir := t.TempDir()

		if err := writeTestHost(dir, packageNamespace, "github.com/spf13/cobra/doc", nil, nil, nil, nil, nil, "", nil, "", shadowed, nil); err != nil {
			t.Fatal(err)
		}

		body, err := os.ReadFile(filepath.Join(dir, testHostFileName))
		if err != nil {
			t.Fatal(err)
		}

		want := "using go.testing_runtime;"
		if shadowed {
			want = "using global::go.testing_runtime;"
		}

		if !strings.Contains(string(body), want+"\r\n") {
			t.Errorf("shadowed=%v: host must carry %q:\n%s", shadowed, want, body)
		}
	}

	resetPackageState(&packages.Package{})
}
