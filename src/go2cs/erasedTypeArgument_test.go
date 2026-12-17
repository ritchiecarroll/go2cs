// erasedTypeArgument_test.go - Gbtc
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

// TestErasedTypeParamIsThePointerTypeWhereWritten guards an erased `[P *T]` wherever the source writes it: as a type
// argument (convIdent renders the TypeName as `ж<T>`), as the type of a generic struct's field that is dereferenced
// (convStarExpr), and as the element, key or value of a slice, array, struct, map or channel, where the value goes in
// as the box `Ꮡp` and not as its deref alias. One line per mechanism. Behavioral PointerCoreConstraints runs the
// shapes against Go.
func TestErasedTypeParamIsThePointerTypeWhereWritten(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	mainCs := convertErasedFixture(t, "erasedarg", `package main

type cell struct{ v int }

type slotOf[P *T, T any] struct{ p P }

type intSlot[P ~*int] struct{ p P }

func identity[T any](t T) T { return t }

func viaInt[P *int](p P) int {
	s := intSlot[P]{p: p}
	*s.p += 1
	return *s.p
}

func uses[P *cell](p P) int {
	(*p).v++
	q := identity[P](p)
	u := slotOf[P, cell]{p}
	s := []P{p, q}
	keys := map[P]int{p: 1}
	vals := map[int]P{1: p}
	keys[p] += 2
	ch := make(chan P, 1)
	ch <- p
	return len(s) + keys[p] + (*vals[1]).v + (*u.p).v
}

func main() {
	x := 1
	_ = viaInt(&x) + uses(&cell{v: x})
}
`)

	for _, want := range []string{
		"    var s = new intSlot<ж<nint>>(p: Ꮡp);\n",         // a type argument, and a keyed struct field
		"    s.p.Value += 1;\n",                              // the deref of an erased-P field
		"    var q = identity<ж<cell>>(Ꮡp);\n",               // an explicit function type argument
		"    var u = new slotOf<ж<cell>, cell>(Ꮡp);\n",       // a positional struct field
		"    var s = slice<ж<cell>>([Ꮡp, q]);\n",             // a slice element
		"    var keys = new map<ж<cell>, nint>{[Ꮡp] = 1};\n", // a map literal key
		"    var vals = new map<nint, ж<cell>>{[1] = Ꮡp};\n", // a map literal value
		"    keys[Ꮡp] += 2;\n",                               // a map index key
		"    ch.ᐸꟷ(Ꮡp);\n",                                   // a channel send
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("an erased P lost its pointer form: want %q in main.cs:\n%s", want, mainCs)
		}
	}
}

// convertErasedFixture converts a one-file module named example.com/<name> with the real converter and returns its
// main.cs with LF line endings.
func convertErasedFixture(t *testing.T, name, source string) string {
	t.Helper()

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/"+name+"\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), source)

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

	return strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", name, "main.cs")), "\r\n", "\n")
}

// TestErasedTypeParamGoesIntoACompositeLiteralAsTheBox guards the literal paths an erased `[P *T]` value takes beyond
// the typed element list: a KEYED array or slice element (the sparse form, convKeyValueExpr), which a plain `*T`
// parameter's keyed element shares; the inner literal of a nested ELIDED one (elidedPointerElemContext); and an
// anonymous struct or local type over P, whose lifted declaration binds what P's pointer type mentions and not P
// (localTypeUsedTypeParams). One line per mechanism. Behavioral PointerCoreConstraints runs the shapes against Go.
func TestErasedTypeParamGoesIntoACompositeLiteralAsTheBox(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	mainCs := convertErasedFixture(t, "erasedlit", `package main

type cell struct{ v int }

func keyed[P *cell](p P) int {
	a := [...]P{1: p}
	(*a[1]).v++
	return (*p).v
}

func keyedPlain(p *cell) int {
	s := []*cell{2: p}
	s[2].v++
	return p.v
}

func nested[P *cell](p P) int {
	ss := [][]P{{p}}
	(*ss[0][0]).v++
	return (*p).v
}

func anon[P *cell](p P) int {
	st := struct{ p P }{p}
	(*st.p).v++
	return (*p).v
}

func local[P *T, T any](p P) T {
	type pair struct{ a P }
	pr := pair{p}
	return *pr.a
}

func main() {
	c := cell{}
	_ = keyed(&c) + keyedPlain(&c) + nested(&c) + anon(&c) + local(&c).v
}
`)

	for _, want := range []string{
		"    var a = new array<ж<cell>>(2){[1] = Ꮡp};\n",    // a keyed element of an erased P
		"    var s = new slice<ж<cell>>(3){[2] = Ꮡp};\n",    // a keyed element of a plain *T parameter
		"    var ss = slice<slice<ж<cell>>>([[Ꮡp]]);\n",     // the inner literal of a nested elided one
		"internal partial struct anon_st /*dyn*/ {\n",       // an anonymous struct over an erased P binds nothing
		"    var st = new anon_st(Ꮡp);\n",                   // and its use site names no P
		"internal partial struct local_pair<T> /*dyn*/ {\n", // a local type over [P *T, T any] binds T
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("an erased P lost its pointer form in a literal: want %q in main.cs:\n%s", want, mainCs)
		}
	}
}

// TestLocalNonStructTypeBindsTheTypeParameters guards a slice, array, map, channel, func or defined-over-instantiation
// type declared in a generic function: its lifted declaration binds the enclosing type parameters it names, as a
// lifted local struct's does (liftedDeclTypeParams), every use names the constructed type (liftLocalTypeDecl's
// registration), and a slice over an erased P spells P's pointer type (visitArrayType). One line per mechanism.
// Behavioral GenericLiftAndDeepEmbed and PointerCoreConstraints run the shapes against Go.
func TestLocalNonStructTypeBindsTheTypeParameters(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	mainCs := convertErasedFixture(t, "localgeneric", `package main

import "sync/atomic"

type cell struct{ v int }

type bag[T any] struct{ items []T }

func (b *bag[T]) size() int {
	type ts []T
	return len(ts(b.items))
}

func kinds[K comparable, V any](k K, v V) V {
	type ch chan V
	type fn func(K) V
	type ks map[K][]V
	type ap atomic.Pointer[V]
	c := make(ch, 1)
	c <- v
	f := fn(func(K) V { return v })
	m := ks{k: nil}
	var q ap
	_, _ = m, q
	return f(<-c)
}

func erased[P *cell](p P) int {
	type ps []P
	return len(ps{p})
}

func main() {
	c := cell{}
	_ = (&bag[int]{}).size() + kinds(1, 2) + erased(&c)
}
`)

	for _, want := range []string{
		"internal partial struct size_ts<T> /*[]T*/;\n",                                        // a slice over a receiver's parameter
		"    return len((size_ts<T>)b.items);\n",                                               // and its use names the constructed type
		"internal partial struct kinds_ch<V> /*chan V*/;\n",                                    // a channel binds the one it names
		"internal delegate V kinds_fn<K, V>(K _Δp0);\n",                                        // a func type
		"internal partial struct kinds_ks<K, V> /*map[K, slice<V>]*/;\n",                       // a map
		"internal partial struct kinds_ap<V> /*global::go.sync.atomic_package.Pointer<V>*/;\n", // a type over an instantiation
		"internal partial struct erased_ps /*[]ж<cell>*/;\n",                                   // a slice over an erased P binds nothing
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("a local type over a type parameter lost its binding: want %q in main.cs:\n%s", want, mainCs)
		}
	}
}

// TestPointerParamIntoInterfaceElementIsTheBox guards a keyed or positional element of an interface-typed slice,
// array or map literal from a pointer parameter: the element's adapter wraps the pointer
// (`Ꮡp`), never the dereferenced value, which the adapter cannot take (CS1503) and which would be a copy.
func TestPointerParamIntoInterfaceElementIsTheBox(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	mainCs := convertErasedFixture(t, "ifaceelem", `package main

import "fmt"

type cell struct{ v int }

func (c *cell) String() string { return fmt.Sprint(c.v) }

func plain(p *cell) int {
	s := []fmt.Stringer{1: p}
	a := [...]fmt.Stringer{2: p}
	m := map[int]fmt.Stringer{1: p}
	l := []fmt.Stringer{p}
	p.v++
	return len(s) + len(a) + len(m) + len(l)
}

func main() {
	c := cell{}
	_ = plain(&c)
}
`)

	for _, want := range []string{
		"[1] = new cellжStringer(Ꮡp)}", // a keyed slice element and a keyed map value
		"[2] = new cellжStringer(Ꮡp)}", // a keyed array element
		"([new cellжStringer(Ꮡp)])",    // a positional element
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("a pointer parameter went into an interface element as its value: want %q in main.cs:\n%s", want, mainCs)
		}
	}

	if strings.Contains(mainCs, "Stringer(p)") {
		t.Errorf("an interface element wraps the dereferenced value of a pointer parameter:\n%s", mainCs)
	}
}
