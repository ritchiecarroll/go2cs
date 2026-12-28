// genericStructConversion_test.go - Gbtc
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

// TestStructTypeParamConversionTakesStructcast pins a conversion between a named struct type and a type parameter whose
// type set holds only struct types, or between two such parameters: C# has none (CS0030), so it is golib's structcast,
// the operand's storage read as the other type. An operand of an unnamed struct type takes it as well. A struct that may hold
// an array, in a field of its own, of a struct in it, or in one term of the type set, is copied there: the result shared the
// array with the operand, and list answered [{[100 2]}] where Go answers [{[1 2]}] (row StructTypeParameterForms). The control
// is a parameter of a numeric type set.
func TestStructTypeParamConversionTakesStructcast(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	mainCS, _ := convertStructConversionModule(t, map[string]string{"main.go": `package main

type whole struct{ X, Y int }

type left whole

type right whole

type grid struct{ Cells [2]int }

type board grid

type number interface{ ~int | ~float64 }

func to[T left | right](b whole) T { return T(b) }

func from[T left | right](v T) whole { return whole(v) }

func between[T, U left | right](v T) U { return U(v) }

func literal[T ~struct{ X, Y int }](v T) whole { return whole(v) }

type cells struct{ In grid }

func list[T ~struct{ Cells [2]int }](x grid) []T {
	t := T(x)
	x.Cells[0] = 100
	return []T{t}
}

func nested[T ~struct{ In grid }](x cells) []T {
	t := T(x)
	x.In.Cells[0] = 100
	return []T{t}
}

func fromGrid[G board | grid](g G) grid { return grid(g) }

type pair[E any] struct{ V E }

func held[P pair[E], E any](p pair[E]) P { return P(p) }

func numeric[N number](n N) int { return int(n) }

func unnamed[T ~struct{ X, Y int }](v struct{ X, Y int }) T { return T(v) }

func main() {
	b := whole{1, 2}
	println(from(to[left](b)).X, from(between[left, right](left(b))).Y, literal(b).X, numeric(2.5))
	println(fromGrid(board{}).Cells[0], whole(unnamed[left](struct{ X, Y int }{3, 4})).X)
	println(len(list[board](grid{})), len(nested[cells](cells{})), held[pair[int]](pair[int]{V: 5}) == pair[int]{V: 5})
}
`})

	for _, want := range []string{
		"return builtin.structcast<whole, T>(b);",
		"return builtin.structcast<T, whole>(v);",
		"return builtin.structcast<T, U>(v);",
		"var t = builtin.structcast<grid, T>(x).ΔCopy();",
		"var t = builtin.structcast<cells, T>(x).ΔCopy();",
		"return builtin.structcast<G, grid>(g).ΔCopy();",
		"return builtin.structcast<pair<E>, P>(p).ΔCopy();",
		"return builtin.structcast<unnamed_v, T>(v);",
		// The control keeps its emission.
		"return builtin.ConvertNumeric<nint, N>(n);",
	} {
		if !strings.Contains(mainCS, want) {
			t.Errorf("main.cs is missing\n  %s\n%s", want, mainCS)
		}
	}

	if got := strings.Count(mainCS, "structcast<"); got != 9 {
		t.Errorf("main.cs has %d structcast calls, want 9: the control takes none\n%s", got, mainCS)
	}
}

// TestGenericStructConversionTakesNoOperator pins a conversion between two struct types where a generic one leaves C#
// no operator to declare (CS0030 at the site): two generic types of one package, two whose type arguments do not
// correspond, a generic type and a type of another package, an exported non-generic type and an unexported generic one,
// and any of them written in a type parameter. Each is golib's structcast and records no GoImplicitConv. The controls
// keep the operator a type of the package or its wrapper declares: a non-generic side of this package, a type written
// over the other (directly, through another, and inside a generic function), and a pair with an unnamed struct field,
// whose two lifts share no storage and whose cast names the site.
func TestGenericStructConversionTakesNoOperator(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	mainCS, infoCS := convertStructConversionModule(t, map[string]string{"lib/lib.go": `package lib

type Pt[T any] struct{ V T }

type Raw struct{ V int }

type PtInt Pt[int]

type PtInts PtInt
`, "main.go": `package main

import "example.com/structconv/lib"

type A[T any] struct{ V T }

type B[T any] struct{ V T }

type Two[K comparable, W any] struct{ V W }

type hidden[T any] struct{ V T }

type Plain struct{ V int }

type Over[T any] A[T]

type Further[T any] Over[T]

type mine lib.PtInt

type U1[T any] struct{ F struct{ X T } }

type U2[T any] struct{ F struct{ X T } }

func open[T any](b B[T]) A[T] { return A[T](b) }

func openForeign[T any](b B[T]) lib.Pt[T] { return lib.Pt[T](b) }

func openOver[T any](a A[T]) Over[T] { return Over[T](a) }

func openFurther[T any](a A[T]) Further[T] { return Further[T](a) }

func openPlain[T any](p Plain) A[int] { return A[int](p) }

func main() {
	a := A[int]{V: 1}
	b := B[int]{V: 2}
	two := Two[string, int]{V: 3}
	h := hidden[int]{V: 4}
	pt := lib.Pt[int]{V: 5}
	raw := lib.Raw{V: 6}
	plain := Plain{V: 7}
	over := Over[int]{V: 8}
	further := Further[int]{V: 9}
	u := U1[int]{}
	println(A[int](b).V, A[int](two).V, Two[string, int](a).V, lib.Pt[int](a).V, A[int](pt).V, lib.Raw(b).V, B[int](raw).V)
	println(Plain(h).V, hidden[int](plain).V)
	println(Plain(b).V, B[int](plain).V, A[int](over).V, Over[int](a).V, A[int](further).V, U2[int](u).F.X)
	println(lib.PtInts(pt).V, lib.Pt[int](lib.PtInts(pt)).V, lib.PtInt(pt).V, mine(pt).V, mine(b).V, B[int](mine(pt)).V)
	println(open(b).V, openForeign(b).V, openOver(a).V, openFurther(a).V, openPlain[string](plain).V)
}
`})

	for _, want := range []string{
		"builtin.structcast<B<nint>, A<nint>>(b).V",
		// A definition of the other package between the two: its wrapper declares no operator for the one further down.
		"builtin.structcast<lib.Pt<nint>, lib.PtInts>(pt).V",
		"builtin.structcast<lib.PtInts, lib.Pt<nint>>(",
		"((lib.PtInt)pt).V",
		"builtin.structcast<lib.Pt<nint>, mine>(pt).V",
		// A type of this package over the other's has no fields here for an operator to an unrelated generic type.
		"builtin.structcast<B<nint>, mine>(b).V",
		"builtin.structcast<mine, B<nint>>(",
		"builtin.structcast<Two<@string, nint>, A<nint>>(two).V",
		"builtin.structcast<A<nint>, Two<@string, nint>>(a).V",
		"builtin.structcast<A<nint>, lib.Pt<nint>>(a).V",
		"builtin.structcast<lib.Pt<nint>, A<nint>>(pt).V",
		"builtin.structcast<B<nint>, lib.Raw>(b).V",
		"builtin.structcast<lib.Raw, B<nint>>(raw).V",
		"builtin.structcast<hidden<nint>, Plain>(h).V",
		"builtin.structcast<Plain, hidden<nint>>(plain).V",
		// A copy, as Go's: T can be an array, whose storage the two would share.
		"return builtin.structcast<B<T>, A<T>>(b).ΔClone();",
		"return builtin.structcast<B<T>, lib.Pt<T>>(b).ΔClone();",
		"return builtin.structcast<A<T>, Further<T>>(a).ΔClone();",
		// The controls: an operator binds, or the cast names the site.
		"((Plain)b).V",
		"((B<nint>)plain).V",
		"((A<nint>)over).V",
		"((Over<nint>)a).V",
		"((A<nint>)further).V",
		"((U2<nint>)u).F.X",
		"return ((Over<T>)a).ΔClone();",
		"return (A<nint>)p;",
	} {
		if !strings.Contains(mainCS, want) {
			t.Errorf("main.cs is missing\n  %s\n%s", want, mainCS)
		}
	}

	// A record declares an operator, so only the pairs with one may have it.
	for _, line := range strings.Split(infoCS, "\n") {
		if !strings.Contains(line, "[assembly: GoImplicitConv<") {
			continue
		}

		if strings.Contains(line, "Plain") && !strings.Contains(line, "hidden") || strings.Contains(line, "Further") || strings.Contains(line, "U1") {
			continue
		}

		t.Errorf("package_info.cs records an operator no type can declare:\n  %s", strings.TrimSpace(line))
	}
}

// convertStructConversionModule converts the module of files and answers its main.cs and package_info.cs.
func convertStructConversionModule(t *testing.T, files map[string]string) (mainCS, infoCS string) {
	t.Helper()

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/structconv\n\ngo 1.24\n")

	for name, text := range files {
		writeModuleFile(t, filepath.Join(appDir, filepath.FromSlash(name)), text)
	}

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

	mainDir := filepath.Join(options.go2csPath, "src", "example.com", "structconv")

	return readGenerated(t, filepath.Join(mainDir, "main.cs")), readGenerated(t, filepath.Join(mainDir, "package_info.cs"))
}
