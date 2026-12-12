// implementerConstraintInstances_test.go - Gbtc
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

// TestImplementerConstraintRecordedForEveryInstantiation pins that a constraint with a method and a type term
// (`interface{ ~int; String() string }`) is recorded for each type argument however T is bound: from a slice, an
// array, a map, a pointer, a function's parameter or result, a struct field, an explicit type argument, a generic
// TYPE and the inline spelling, not only from an argument of type T itself. A generic caller forwarding its own T
// records nothing for T: its own instantiation names the concrete type. The behavioral guard is
// TermMethodIndirectBinding.
func TestImplementerConstraintRecordedForEveryInstantiation(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/termmethod\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type numStringer interface {
	~int
	String() string
}

func slice[T numStringer](xs []T) string      { return xs[0].String() }
func arr[T numStringer](xs [2]T) string       { return xs[0].String() }
func mp[T numStringer](m map[string]T) string { return m["k"].String() }
func ptr[T numStringer](p *T) string          { return (*p).String() }
func sink[T numStringer](f func(T) string) string { return f(5) }
func ret[T numStringer]() T                   { var z T; return z + 1 }

func inline[T interface {
	~int
	String() string
}](xs []T) string {
	return xs[0].String()
}

func outer[T numStringer](xs []T) string { return slice(xs) }

type Box[T numStringer] struct{ v T }

func (b Box[T]) Show() string { return b.v.String() }

type aInt int
type bInt int
type cInt int
type dInt int
type eInt int
type fInt int
type gInt int
type hInt int
type iInt int

func (g aInt) String() string { return fmt.Sprint(int(g)) }
func (g bInt) String() string { return fmt.Sprint(int(g)) }
func (g cInt) String() string { return fmt.Sprint(int(g)) }
func (g dInt) String() string { return fmt.Sprint(int(g)) }
func (g eInt) String() string { return fmt.Sprint(int(g)) }
func (g fInt) String() string { return fmt.Sprint(int(g)) }
func (g gInt) String() string { return fmt.Sprint(int(g)) }
func (g hInt) String() string { return fmt.Sprint(int(g)) }
func (g iInt) String() string { return fmt.Sprint(int(g)) }

func main() {
	d := dInt(4)
	fmt.Println(slice([]aInt{1}), arr([2]bInt{}), mp(map[string]cInt{}), ptr(&d))
	fmt.Println(sink(func(x eInt) string { return x.String() }), ret[fInt](), Box[gInt]{}.Show())
	fmt.Println(inline([]hInt{1}), outer([]iInt{1}))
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

	info := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "termmethod", "package_info.cs"))

	for _, arm := range []struct{ route, typeName, iface string }{
		{"a slice", "aInt", "numStringer"},
		{"an array", "bInt", "numStringer"},
		{"a map", "cInt", "numStringer"},
		{"a pointer", "dInt", "numStringer"},
		{"a function's parameter", "eInt", "numStringer"},
		{"an explicit type argument for a result", "fInt", "numStringer"},
		{"a generic type", "gInt", "numStringer"},
		{"the inline spelling", "hInt", "inline_T"},
		{"a generic caller's own instantiation", "iInt", "numStringer"},
	} {
		want := "[assembly: GoImplement(typeof(" + arm.typeName + "), typeof(" + arm.iface + "<" + arm.typeName + ">))]"

		if !strings.Contains(info, want) {
			t.Errorf("T bound through %s: missing %s", arm.route, want)
		}
	}

	if strings.Contains(info, "typeof(T)") {
		t.Errorf("a forwarded type parameter is recorded as a type argument")
	}

	if t.Failed() {
		t.Logf("package_info.cs:\n%s", info)
	}
}

// TestImplementerConstraintRecordedByTheDeclaringPackage pins that a package's own type satisfying a
// constraint it declares with a method beside a type term, exported or not, is recorded by THAT package, though only
// an importer instantiates it (`lib.Join([]lib.L{1, 2})`, or `lib.Total([]lib.U{3})` through an exported function over
// an unexported constraint): no other assembly can implement `Shower<L>` on L. The importer records nothing for the
// pair. The behavioral guard is TermMethodIndirectBinding's lib.Mark.
func TestImplementerConstraintRecordedByTheDeclaringPackage(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/termlib\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

import "fmt"

type Shower interface {
	~int
	String() string
}

type L int

func (l L) String() string { return fmt.Sprint(int(l)) }

type plain int

func Join[T Shower](xs []T) string { return xs[0].String() }

type shower interface {
	~int
	Count() int
}

type U int

func (u U) Count() int { return int(u) }

func Total[T shower](xs []T) int { return xs[0].Count() }
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"example.com/termlib/lib"
	"fmt"
)

func main() {
	fmt.Println(lib.Join([]lib.L{1, 2}), lib.Total([]lib.U{3}))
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

	dir := filepath.Join(options.go2csPath, "src", "example.com", "termlib")
	libInfo := readGenerated(t, filepath.Join(dir, "lib", "package_info.cs"))
	mainInfo := readGenerated(t, filepath.Join(dir, "package_info.cs"))

	if want := "[assembly: GoImplement(typeof(L), typeof(Shower<L>))]"; !strings.Contains(libInfo, want) {
		t.Errorf("the declaring package does not record its own type: missing %s", want)
	}

	if want := "[assembly: GoImplement(typeof(U), typeof(shower<U>))]"; !strings.Contains(libInfo, want) {
		t.Errorf("the declaring package does not record its own type against its unexported constraint: missing %s", want)
	}

	if strings.Contains(libInfo, "typeof(plain)") {
		t.Errorf("a type with no String method is recorded")
	}

	for _, line := range strings.Split(mainInfo, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "[assembly: GoImplement") && strings.Contains(strings.ToLower(line), "shower") {
			t.Errorf("the importer records the library's pair: %s", strings.TrimSpace(line))
		}
	}

	if t.Failed() {
		t.Logf("lib/package_info.cs:\n%s\npackage_info.cs:\n%s", libInfo, mainInfo)
	}
}
