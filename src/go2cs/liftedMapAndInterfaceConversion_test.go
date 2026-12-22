// liftedMapAndInterfaceConversion_test.go - Gbtc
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

// liftedMapAndInterfaceConversionModule holds both shapes of the two lifts no site made: a defined map whose key or
// value reaches an anonymous struct or interface (and a defined slice or array whose element reaches one through a
// composition), and an anonymous interface literal written only as a conversion's target. Each was emitted as raw
// Go, and the conversion refused it (rc 1, unresolved dynamic type).
const liftedMapAndInterfaceConversionModule = `package main

import "fmt"

// A function above the map it builds: the map's lift is pending, so the literal adopts it.
func use() int {
	u := U{"a": {X: 1}}
	return u["a"].X
}

type U map[string]struct{ X int }

type K map[struct{ A, B int }]string

type B map[struct{ K int }]struct{ V string }

type P map[string]*struct{ Z int }

type I map[string]interface{ M() int }

// A defined slice or array whose element reaches an anonymous struct through a composition.
type S []map[string]struct{ W int }

type A [2]*struct{ Q int }

// A component reaching two literals lifts both: a nested map's key and value, under the map and the array arm, and an
// interface beside a struct.
type N map[string]map[struct{ A int }]struct{ B int }

type S2 []map[struct{ J int }]struct{ V int }

type W map[string]map[interface {
	M() int
	String() string
}]struct{ C int }

type v struct{ n int }

func (x v) M() int         { return x.n }
func (x v) String() string { return fmt.Sprint("v", x.n) }
func (x v) Foo() int       { return x.n + 1 }

func main() {
	k := K{{A: 1, B: 2}: "x"}
	b := B{{K: 1}: {V: "one"}}
	p := P{"a": {Z: 5}}
	i := I{"a": v{4}}
	sm := S{{"a": {W: 6}}}
	ap := A{{Q: 7}, nil}
	n := N{"x": {{A: 1}: {B: 2}}}
	s2 := S2{{{J: 1}: {V: 5}}}
	w := W{"a": {v{2}: {C: 9}}}

	type L map[int]struct{ Y int }
	l := L{1: {Y: 9}}

	// Conversion-only literals: read through a selector and through a type assertion.
	fmt.Println(interface{ String() string }(v{1}).String())
	s, ok := interface{ String() string }(v{2}).(fmt.Stringer)

	// A literal another site also writes keeps that site's lift.
	c := interface{ Foo() int }(v{3})
	var d interface{ Foo() int } = v{3}

	fmt.Println(use(), k[struct{ A, B int }{1, 2}], b[struct{ K int }{1}].V, p["a"].Z, i["a"].M(), l[1].Y, sm[0]["a"].W, ap[0].Q, s, ok, c.Foo(), d.Foo(), n["x"][struct{ A int }{1}].B, s2[0][struct{ J int }{1}].V, len(w["a"]))
}
`

func TestNamedMapAndConversionOnlyInterfaceLiteralsLift(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/liftmap\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), liftedMapAndInterfaceConversionModule)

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

	converter := NewModuleConverter(options)

	if err := converter.ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "liftmap", "main.cs"))

	for _, want := range []string{
		"partial struct U /*map[@string, Uᴛ1]*/;",
		"var u = new U(new map<@string, Uᴛ1>{",
		"partial struct K /*map[Kᴛ1, @string]*/;",
		"partial struct B /*map[Bᴛ1, Bᴛ2]*/;",
		"partial struct P /*map[@string, ж<Pᴛ1>]*/;",
		"partial interface Iᴛ1 /*dyn*/ {",
		"partial struct I /*map[@string, Iᴛ1]*/;",
		"/*map[nint, main_L]*/;",
		"partial struct S /*[]map<@string, Sᴛ1>*/;",
		"partial struct A /*[2]ж<Aᴛ1>*/;",
		"partial struct N /*map[@string, map<Nᴛ2, Nᴛ1>]*/;",
		"partial struct S2 /*[]map<S2ᴛ2, S2ᴛ1>*/;",
		"partial interface Wᴛ2 /*dyn*/ {",
		"partial struct W /*map[@string, map<Wᴛ2, Wᴛ1>]*/;",
		"fmt.Println(((main_type)(new v(1))).String());",
		"((main_type)(new v(2)))._<fmt.Stringer>(",
		"var c = (main_d)(new v(3));",
		"main_d d = new v(3);",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("main.cs: want %q:\n%s", want, mainCs)
		}
	}

	// One lift per Go type: the function above the map adopted the map's own lift.
	if strings.Contains(mainCs, "use_type") {
		t.Errorf("main.cs: the function above the map minted a lift of its own:\n%s", mainCs)
	}

	for _, raw := range []string{"struct{", "interface{", dynamicTypeMarkerPrefix} {
		if strings.Contains(mainCs, raw) {
			t.Errorf("main.cs: raw Go type text %q survived:\n%s", raw, mainCs)
		}
	}
}
