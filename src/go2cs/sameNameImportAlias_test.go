// sameNameImportAlias_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Two imported packages that share a NAME and each export a type alias of the same name — a/foo and
// b/foo, both `package foo` exporting `Alias` — were recorded under ONE imported-type-alias key,
// `foo.Alias`, so both references rendered the single `global using fooꓸAlias` bound to whichever
// package loaded last: a/foo's value typed as b/foo's type (CS0029). Each reference must name its
// own package's target, and the shared alias name must not be declared at all.
func TestSameNamedImportsKeepTheirOwnTypeAliases(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/samename\n\ngo 1.23\n")
	// Kind is also the name of a method of S. Until methods left the package class (2026-11-11) each
	// package renamed its Kind and published `Kind` as an exported alias of its own ΔKind: the same
	// ambiguity through a NAMED type. Each Kind now keeps its Go name and is reached through its own
	// import, like any other member.
	writeModuleFile(t, filepath.Join(appDir, "a", "foo", "foo.go"), "package foo\n\ntype Inner struct{ N int }\n\ntype Alias = Inner\n\ntype Kind int\n\ntype S struct{}\n\nfunc (S) Kind() Kind { return 1 }\n")
	writeModuleFile(t, filepath.Join(appDir, "b", "foo", "foo.go"), "package foo\n\ntype Other struct{ S string }\n\ntype Alias = Other\n\ntype Kind string\n\ntype S struct{}\n\nfunc (S) Kind() Kind { return \"b\" }\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"

	afoo "example.com/samename/a/foo"
	bfoo "example.com/samename/b/foo"
)

type holder struct {
	pick func(int) bfoo.Kind
}

type D afoo.Alias

func main() {
	var x afoo.Alias = afoo.Inner{N: 1}
	var y bfoo.Alias = bfoo.Other{S: "s"}
	z := afoo.Alias{N: 2}
	var ka afoo.Kind = afoo.S{}.Kind()
	var conv func(afoo.Kind) bfoo.Kind = func(k afoo.Kind) bfoo.Kind { return bfoo.Kind(fmt.Sprint(k)) }
	h := holder{pick: func(int) bfoo.Kind { return bfoo.S{}.Kind() }}
	kb := bfoo.Kind("x")
	d := D{N: 5}
	fmt.Println(x.N, y.S, z.N, ka, conv(afoo.Kind(3)), h.pick(0), kb, d.N)
}
`)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	outDir := filepath.Join(options.go2csPath, "src", "example.com", "samename")
	mainCs := readGenerated(t, filepath.Join(outDir, "main.cs"))
	packageInfo := readGenerated(t, filepath.Join(outDir, "package_info.cs"))

	for _, want := range []string{
		"afoo.Inner x",         // a/foo's Alias, rendered through its target
		"bfoo.Other y",         // b/foo's Alias
		"new afoo.Inner(N: 2)", // a composite literal written through the alias
		"afoo.Kind ka",         // a/foo's own Kind
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("missing %q in:\n%s", want, mainCs)
		}
	}

	// The FIFTH arm: a reference to a same-named import's own type spells that package's member in
	// every position -- a func type's parameter and result (a local and a struct field) and a
	// conversion (logrus' hooks/slog test: `Func<…, slog.Level>`, CS0426). No Kind carries a marker.
	if strings.Contains(mainCs, ShadowVarMarker+"Kind") {
		t.Errorf("a type named like a method of its package must keep its Go name in:\n%s", mainCs)
	}

	for _, want := range []string{"Func<nint, bfoo.Kind> pick", "Func<afoo.Kind, bfoo.Kind> conv", "conv((afoo.Kind)3)"} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("missing the member %q in:\n%s", want, mainCs)
		}
	}

	// A defined type over an ambiguous alias renders its underlying through the FULLY qualified
	// renderer (getFullyQualifiedTypeName's twin of the alias-qualified arm): its definition must name
	// a/foo's target, not the shared key `foo.Alias` that no `global using` declares.
	if want := `partial struct D /*global::go.example.com.samename.a.foo_package.Inner*/;`; !strings.Contains(mainCs, want) {
		t.Errorf("missing the fully qualified alias target %q in:\n%s", want, mainCs)
	}

	// Both imports are renamed, so each package's types render through its own alias; supplying the
	// canonical `using foo = …` for each would declare one alias name twice (CS1537).
	if count := strings.Count(mainCs, "using foo = "); count > 1 {
		t.Errorf("%d canonical `using foo` directives, one alias name for two packages, in:\n%s", count, mainCs)
	}

	if strings.Contains(packageInfo, "fooꓸAlias") || strings.Contains(packageInfo, "fooꓸKind") {
		t.Errorf("the shared alias name is declared, though it has two meanings, in:\n%s", packageInfo)
	}
}

// One of the two same-named packages need not publish anything: a type it declares under the name the other one
// publishes as an alias was read as that alias. go-control-plane's discovery service writes genproto's
// `status.Status` in one file and imports grpc's `status`, which exports `type Status = internal/status.Status`, in
// another; the field `ErrorDetail *status.Status` was declared with grpc's type, and grpc then failed where it read
// the field (CS0029). Every reference must name the package go/types resolved it to, in both files.
func TestTypeKeepsItsPackageBesideASameNamedAlias(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/stat\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "rpc", "status", "status.go"), "package status\n\ntype Status struct{ Code int }\n\nfunc (s *Status) GetCode() int { return s.Code }\n")
	writeModuleFile(t, filepath.Join(appDir, "wire", "internal", "status", "status.go"), "package status\n\ntype Status struct{ Text string }\n")
	writeModuleFile(t, filepath.Join(appDir, "wire", "status", "status.go"), "package status\n\nimport \"example.com/stat/wire/internal/status\"\n\ntype Status = status.Status\n\nfunc New(text string) *Status { return &Status{Text: text} }\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"

	"example.com/stat/wire/status"
)

var last status.Status

func text(s *status.Status) string { return s.Text }

func main() {
	last = *status.New("wire")
	all := []*status.Status{status.New("one"), {Text: "two"}}
	r := newResponse(5)
	fmt.Println(last.Text, text(all[0]), text(all[1]), r.ErrorDetail.GetCode(), r.byName["x"].Code, len(r.All), detail(r).Code)
}
`)
	writeModuleFile(t, filepath.Join(appDir, "response.go"), `package main

import "example.com/stat/rpc/status"

type response struct {
	ErrorDetail *status.Status
	All         []status.Status
	byName      map[string]*status.Status
	pick        func(status.Status) *status.Status
}

func newResponse(code int) *response {
	value := status.Status{Code: code}
	pointer := &value
	return &response{
		ErrorDetail: pointer,
		All:         []status.Status{value, {Code: 7}},
		byName:      map[string]*status.Status{"x": {Code: 8}},
		pick:        func(s status.Status) *status.Status { return &s },
	}
}
`)
	writeModuleFile(t, filepath.Join(appDir, "transitive.go"), `package main

func detail(r *response) (result struct{ Code int }) {
	value := r.pick(r.All[1])
	copied := *value
	p := &copied
	p.Code++
	result.Code = copied.Code
	return
}
`)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	outDir := filepath.Join(options.go2csPath, "src", "example.com", "stat")

	for _, want := range []struct{ file, text string }{
		// The field, the slice, the map and the func type all name the package response.go imports.
		{"response.cs", "using status = go.example.com.stat.rpc.status_package;"},
		{"response.cs", "public ж<status.Status> ErrorDetail;"},
		{"response.cs", "public slice<status.Status> All;"},
		{"response.cs", "internal map<@string, ж<status.Status>> byName;"},
		{"response.cs", "internal Func<status.Status, ж<status.Status>> pick;"},
		{"response.cs", "heap<example.com.stat.rpc.status_package.Status>"},
		// The value whose package transitive.go does not import.
		{"transitive.cs", "heap<example.com.stat.rpc.status_package.Status>"},
		// The other package's alias, through its target.
		{"main.cs", "internal static go.example.com.stat.wire.@internal.status_package.Status last;"},
		{"main.cs", "text(ref go.example.com.stat.wire.@internal.status_package.Status s)"},
	} {
		if text := readGenerated(t, filepath.Join(outDir, want.file)); !strings.Contains(text, want.text) {
			t.Errorf("missing %q in %s:\n%s", want.text, want.file, text)
		}
	}

	for _, file := range []string{"main.cs", "response.cs", "transitive.cs", "package_info.cs"} {
		if text := readGenerated(t, filepath.Join(outDir, file)); strings.Contains(text, "statusꓸStatus") {
			t.Errorf("the shared alias name is used, though it has two meanings, in %s:\n%s", file, text)
		}
	}
}

// The full name of such a type starts at `go`, and a package whose imports reach one of Go's own go/ packages has a
// namespace `go.go`, which C# finds first. hugo's fork of html/template is the shape: `type FuncMap =
// template.FuncMap` over its fork of text/template, beside the standard html/template, whose imports reach go/token.
// Each use of the name was CS0234.
func TestASameNamedTypeIsRootedBesideAGoPackage(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/rooted\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "text", "text.go"), "package template\n\ntype FuncMap map[string]any\n")
	writeModuleFile(t, filepath.Join(appDir, "std", "inner", "inner.go"), "package inner\n\ntype Funcs map[string]int\n")
	writeModuleFile(t, filepath.Join(appDir, "std", "std.go"), "package template\n\nimport \"example.com/rooted/std/inner\"\n\ntype FuncMap = inner.Funcs\n\nfunc Size(f FuncMap) int { return len(f) }\n")
	writeModuleFile(t, filepath.Join(appDir, "html", "html.go"), `package template

import (
	"go/token"

	std "example.com/rooted/std"
	template "example.com/rooted/text"
)

type FuncMap = template.FuncMap

var Funcs = template.FuncMap{"a": 1}

type Template struct {
	funcs FuncMap
	pos   token.Pos
}

func (t *Template) Add(funcs FuncMap, apply func(FuncMap) int) int {
	t.funcs = funcs
	return apply(funcs) + std.Size(nil)
}
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import template "example.com/rooted/html"

func main() {
	println((&template.Template{}).Add(template.Funcs, func(f template.FuncMap) int { return len(f) }))
}
`)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	outDir := filepath.Join(options.go2csPath, "src", "example.com", "rooted", "html")
	const name = "go.example.com.rooted.text.template_package.FuncMap"
	rooted := 0

	for _, file := range []string{"html.cs", "package_info.cs"} {
		text := readGenerated(t, filepath.Join(outDir, file))

		for line := range strings.Lines(text) {
			// A using directive outside the namespace and a GoTypeAlias record hold the name as it is.
			if strings.HasPrefix(line, "global using ") || strings.HasPrefix(line, "[assembly: ") {
				continue
			}

			if all, whole := strings.Count(line, name), strings.Count(line, "global::"+name); all != whole {
				t.Errorf("C# reads %q as a name in the namespace go.go, in %s:\n%s", name, file, line)
			} else {
				rooted += whole
			}
		}
	}

	if rooted < 4 {
		t.Errorf("found the full name %d times, want the variable, the field, the parameter and the func type", rooted)
	}
}
