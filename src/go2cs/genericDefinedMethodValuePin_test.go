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
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestDefinedTypeMethodValueEntries pins the METHOD VALUE of a method that a type defined over a struct promotes: a generic
// one (`type gdefined[T any] gbase[T]`), and one declared in a function body (`type local base` in main, base embedding a
// struct whose Set has a pointer receiver). Both take method set entries (definedTypePromotedForwarders.go), and the value
// binds the entry's box form. Before, the function-local type had none: `l.Set` named a member the box does not have
// (CS1061) and `(&l).Set` bound no extension (CS1929). The row LocalDefinedPromotedMethods runs the forms.
func TestDefinedTypeMethodValueEntries(t *testing.T) {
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

	for _, arm := range []struct {
		name, want string
	}{
		{"the generic type's entry", "Set<T>(this ref gdefined<T> recvᴛ, nint v) =>"},
		{"the generic type's method value binds the entry's box form", "var gf = Ꮡg.Set;"},
		{"the function-local type's entry", "Set(this ref main_local recvᴛ, nint v) =>"},
		{"the function-local method value binds the entry's box form", "var lf = Ꮡl.Set;"},
		{"the function-local method value off the address binds it too", `var la = [GoWrapper("(*inner).Set-fm")] (nint p1) => recvʗ1.Set(p1);`},
	} {
		if !strings.Contains(main, arm.want) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}

	if t.Failed() {
		t.Logf("main.cs:\n%s", main)
	}
}

// TestDerefReceiverTakesTheBoxForm pins the receiver form of a pointer method whose body names its receiver as `(*p)`: a
// method value (`f := (*p).Set`), and a call of a method that takes its receiver as a box, one that stores it, returns it or
// is called in parentheses. Go selects through `(*p)` as through p, and the method takes the box as it does for `p.Set`.
// Before, the body was read for the bare p alone, the method took the value-receiver form, and `p.nilcheck()` bound no
// overload on it (CS0411). The row MethodValueDerefReceiver runs the forms.
func TestDerefReceiverTakesTheBoxForm(t *testing.T) {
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

	for _, arm := range []struct {
		name, want string
	}{
		{"the method takes the box", "viaDeref(this ж<plain> Ꮡp)"},
		{"the method value binds the box", "var f = Ꮡp.nilcheck().Set;"},
		{"the implicit twin takes the box", "twinImplicit(this ж<plain> Ꮡp)"},
		{"a storing method's call", "Ꮡp.nilcheck().Keep(v)"},
		{"a returning method's call", "return Ꮡp.nilcheck().Add(v);"},
		{"the parenthesized call takes the box", "viaDerefParenKeep(this ж<plain> Ꮡp, nint v)"},
	} {
		if !strings.Contains(main, arm.want) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}

	if t.Failed() {
		t.Logf("main.cs:\n%s", main)
	}
}
