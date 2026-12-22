// genericDefinedMethodValuePin_test.go - Gbtc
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
	"strings"
	"testing"
)

// TestLocalDefinedMethodValueKnownIssuePinned pins what the converter writes today for a METHOD VALUE of a method a type
// defined in a function body promotes (`type local base` in main, base embedding a struct whose Set has a pointer
// receiver): `l.Set` names `Ꮡl.Set`, a member the box does not have (CS1061), and `(&l).Set` binds no extension
// (CS1929), because no promoted method-set entries are emitted for such a type (definedTypePromotedForwarders.go, "Not
// covered"). docs/KnownIssues.md discloses it. The call beside them converts and runs. A generic defined type had the
// same gap; it has its entries now, and its arms hold that. The pin exists so a change to this emission, the fix
// included, fails here and points at the entry, which must then be updated or retired.
func TestLocalDefinedMethodValueKnownIssuePinned(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/genmethodvalue\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }

type gbase[T any] struct {
	inner
	t T
}

type gdefined[T any] gbase[T]

type base struct{ inner }

func main() {
	var g gdefined[string]
	g.Set(1)
	gf := g.Set
	gf(2)
	fmt.Println(g.v)

	type local base
	var l local
	l.Set(3)
	lf := l.Set
	lf(4)
	la := (&l).Set
	la(5)
	fmt.Println(l.v)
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

	main := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "genmethodvalue", "main.cs"))

	const entry = "docs/KnownIssues.md#a-method-value-of-a-method-a-generic-or-function-local-defined-type-promotes-does-not-build"

	for _, arm := range []struct {
		name, want string
	}{
		{"the generic type's entry", "Set<T>(this ref gdefined<T> recvᴛ, nint v) =>"},
		{"the generic type's method value binds the entry's box form", "var gf = Ꮡg.Set;"},
		{"the function-local call binds through the embed", "Ꮡl.of(main_local.Ꮡinner).Set(3);"},
		{"the function-local method value names a member the box does not have", "var lf = Ꮡl.Set;"},
		{"the function-local method value off the address binds no extension", "var la = (nint p1) => recvʗ1.Set(p1);"},
	} {
		if !strings.Contains(main, arm.want) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}

	if strings.Count(main, "// Go method set entry for ") != 1 {
		t.Errorf("a promoted method-set entry is emitted for the function-local defined type")
	}

	// The entry the pin points at exists under that anchor.
	docs, err := os.ReadFile(filepath.Join("..", "..", "docs", "KnownIssues.md"))

	if err != nil {
		t.Fatalf("read docs/KnownIssues.md: %v", err)
	}

	if anchor := entry[strings.Index(entry, "#")+1:]; !strings.Contains(string(docs), "{#"+anchor+"}") {
		t.Errorf("docs/KnownIssues.md has no {#%s} anchor", anchor)
	}

	if t.Failed() {
		t.Logf("this emission is disclosed at %s; if it changed, update or retire that entry with this test\nmain.cs:\n%s",
			entry, main)
	}
}

// TestDerefReceiverMethodValueKnownIssuePinned pins what the converter writes today for a METHOD VALUE of a pointer
// method taken off the explicitly dereferenced receiver inside a pointer-receiver method (`f := (*p).Set`): the method
// gets the value-receiver form (`this ref plain p`), since its body reads p only through the dereference, and the
// method value then calls `p.nilcheck()` on the ref value, which binds no overload (CS0411). A call of a method that
// takes its receiver as a box fails the same way: one that stores it (`(*p).Keep(v)`), one that returns it
// (`return (*p).Add(v)`), and the parenthesized call (`((*p).Keep)(v)`). The implicit spelling `p.Set` gives the
// method its box and builds; so does `(*q).Set` outside a method. docs/KnownIssues.md discloses it.
// The pin exists so a change to this emission, the fix included, fails here and points at the entry, which must then
// be updated or retired.
func TestDerefReceiverMethodValueKnownIssuePinned(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/derefrecvvalue\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type plain struct{ v int }

var kept *plain

func (p *plain) Set(v int) { p.v = v }

func (p *plain) Keep(v int) {
	p.v = v
	kept = p
}

func (p *plain) Add(v int) *plain {
	p.v += v
	return p
}

func (p *plain) viaDerefKeep(v int) { (*p).Keep(v) }

func (p *plain) viaDerefAdd(v int) *plain { return (*p).Add(v) }

func (p *plain) viaDerefParenKeep(v int) { ((*p).Keep)(v) }

func (p *plain) viaDeref() func(int) {
	f := (*p).Set
	return f
}

func (p *plain) twinImplicit() func(int) {
	f := p.Set
	return f
}

func main() {
	p := &plain{}
	p.viaDeref()(1)
	p.twinImplicit()(2)
	p.viaDerefKeep(3)
	p.viaDerefAdd(4)
	p.viaDerefParenKeep(5)
	fmt.Println(p.v)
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

	main := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "derefrecvvalue", "main.cs"))

	const entry = "docs/KnownIssues.md#a-method-value-off-a-dereferenced-pointer-receiver-does-not-build"

	for _, arm := range []struct {
		name, want string
	}{
		{"the method takes the value-receiver form", "viaDeref(this ref plain p)"},
		{"the method value calls nilcheck on the ref value", "var f = p.nilcheck().Set;"},
		{"the implicit twin takes the box", "twinImplicit(this ж<plain> Ꮡp)"},
		{"a storing method's call calls nilcheck on the ref value", "viaDerefKeep(this ref plain p, nint v) { p.nilcheck().Keep(v); }"},
		{"a returning method's call calls nilcheck on the ref value", "viaDerefAdd(this ref plain p, nint v) { return p.nilcheck().Add(v); }"},
		{"the parenthesized call calls nilcheck on the ref value", "viaDerefParenKeep(this ref plain p, nint v) { p.nilcheck().Keep(v); }"},
	} {
		if !strings.Contains(main, arm.want) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}

	// The entry the pin points at exists under that anchor.
	docs, err := os.ReadFile(filepath.Join("..", "..", "docs", "KnownIssues.md"))

	if err != nil {
		t.Fatalf("read docs/KnownIssues.md: %v", err)
	}

	if anchor := entry[strings.Index(entry, "#")+1:]; !strings.Contains(string(docs), "{#"+anchor+"}") {
		t.Errorf("docs/KnownIssues.md has no {#%s} anchor", anchor)
	}

	if t.Failed() {
		t.Logf("this emission is disclosed at %s; if it changed, update or retire that entry with this test\nmain.cs:\n%s",
			entry, main)
	}
}
