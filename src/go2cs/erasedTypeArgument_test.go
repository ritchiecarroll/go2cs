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

	return readErasedFixtureFile(t, convertErasedFixtureDir(t, name, source), "main.cs")
}

// readErasedFixtureFile reads one generated file of a fixture convertErasedFixtureDir converted, with LF line endings.
func readErasedFixtureFile(t *testing.T, dir, file string) string {
	t.Helper()

	return strings.ReplaceAll(readGenerated(t, filepath.Join(dir, file)), "\r\n", "\n")
}

// convertErasedFixtureDir converts a one-file module named example.com/<name> with the real converter and returns the
// directory its generated files are in.
func convertErasedFixtureDir(t *testing.T, name, source string) string {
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

	return filepath.Join(options.go2csPath, "src", "example.com", name)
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
// type declared in a generic function: its lifted declaration binds every enclosing type parameter, named or not, as a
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
		"internal partial struct size_ts<T> /*[]T*/;\n",                                           // a slice over a receiver's parameter
		"    return len((size_ts<T>)b.items);\n",                                                  // and its use names the constructed type
		"internal partial struct kinds_ch<K, V> /*chan V*/;\n",                                    // a channel binds both, naming one
		"internal delegate V kinds_fn<K, V>(K _Δp0);\n",                                           // a func type
		"internal partial struct kinds_ks<K, V> /*map[K, slice<V>]*/;\n",                          // a map
		"internal partial struct kinds_ap<K, V> /*global::go.sync.atomic_package.Pointer<V>*/;\n", // a type over an instantiation
		"internal partial struct erased_ps /*[]ж<cell>*/;\n",                                      // a slice over an erased P binds nothing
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

// TestErasedAndLocalShapesBindAsTheirOuterForms guards three shapes that each took a path their outer or plain form
// does not: a keyed pointer element of an ELIDED inner interface literal (`[][]incr{{1: p}}`), which must hold the
// box `Ꮡp` as the outer literal's element does; an interface declared in a generic function, which lifts with the
// type parameters it names (`getter<T>`) and whose implementation record names it open; and the address of an erased
// `[P *T]` parameter, which declares the boxed local once, as the address of a plain pointer parameter does.
// Behavioral PointerCoreConstraints and GenericLiftAndDeepEmbed run the shapes against Go.
func TestErasedAndLocalShapesBindAsTheirOuterForms(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	dir := convertErasedFixtureDir(t, "foldshapes", `package main

type cell struct{ v int }

type ctr struct{ n int }

func (c *ctr) Inc() { c.n++ }

type incr interface{ Inc() }

type gval[T any] struct{ v T }

func (g gval[T]) Get() T { return g.v }

func keyedInner(k *ctr) int {
	g := [][]incr{{1: k}}
	m := map[string][]incr{"k": {0: k}}
	a := [1][2]incr{{1: k}}
	return len(g) + len(m) + len(a) + k.n
}

func localIface[T any](v T) T {
	type getter interface{ Get() T }
	var g getter = gval[T]{v}
	return g.Get()
}

func addrErased[P *cell](p P) int {
	q := &p
	(**q).v = 3
	return (*p).v
}

func main() {
	_ = keyedInner(&ctr{})
	_ = localIface(1)
	_ = addrErased(&cell{})
}
`)

	mainCs := readErasedFixtureFile(t, dir, "main.cs")
	packageInfo := readErasedFixtureFile(t, dir, "package_info.cs")

	for _, want := range []string{
		"[new golib.SparseArray<incr>{[1] = new ctrжincr(Ꮡk)}.slice()]",         // a keyed element of an inner slice
		"[\"k\"] = new golib.SparseArray<incr>{[0] = new ctrжincr(Ꮡk)}.slice()", // of a map value's inner slice
		"{new golib.SparseArray<incr>{[1] = new ctrжincr(Ꮡk)}.array(2)}",        // of an inner array
		"internal partial interface localIface_getter<T>",                       // the local interface binds T
		"localIface_getter<T> g = new gval<T>(",                                 // and is named with it
		"ж<cell> pʗp",                                                           // the erased parameter's box
		"ref var p = ref heap(pʗp, out var Ꮡp);",                                // its addressable local
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("want %q in main.cs:\n%s", want, mainCs)
		}
	}

	if got := strings.Count(mainCs, "var p ="); got != 1 {
		t.Errorf("the address of an erased parameter declares its local %d times, want once:\n%s", got, mainCs)
	}

	const record = "[assembly: GoImplement(typeof(gval<>), typeof(localIface_getter<>))]"

	if !strings.Contains(packageInfo, record) {
		t.Errorf("want the open record %q in package_info.cs:\n%s", record, packageInfo)
	}
}

// TestLocalTypesAndHeldReceiversBindTheirOpenForms locks the second fold: a local interface that reaches T only through
// the local interfaces it embeds lifts with T; a local struct of a generic function converted to an interface is
// recorded over its open definition, whatever the interface; and a pointer receiver stored whole as a value (an
// interface element, a map key or value, a var declaration, an any slot) takes the box as its receiver.
func TestLocalTypesAndHeldReceiversBindTheirOpenForms(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	dir := convertErasedFixtureDir(t, "foldshapes2", `package main

import "fmt"

type gval[T any] struct{ v T }

func (g gval[T]) Get() T { return g.v }

func (g *gval[T]) Set(v T) { g.v = v }

type peeker[T any] interface{ Get() T }

type label string

func (l label) String() string { return string(l) }

func embeds[T any](x any) bool {
	type getter interface{ Get() T }
	type setter interface{ Set(T) }
	type both interface {
		getter
		setter
	}
	_, ok := x.(both)
	var held both = &gval[T]{}
	return ok && held != nil
}

func wrapped[T any](v T) string {
	type wrap struct{ gval[T] }
	type tagged struct {
		label
		v T
	}
	var d peeker[T] = wrap{gval[T]{v}}
	var s fmt.Stringer = tagged{"t", v}
	_ = d
	return s.String()
}

type incr interface{ Inc() }

type rctr struct{ n int }

func (r *rctr) Inc() { r.n++ }

func (r *rctr) held() int {
	g := []incr{1: r}
	m := map[*rctr]incr{r: r}
	var w any = r
	_, _, _ = g, m, w
	return r.n
}

func main() {
	_ = embeds[int](nil)
	_ = wrapped(1)
	_ = (&rctr{}).held()
}
`)

	mainCs := readErasedFixtureFile(t, dir, "main.cs")
	packageInfo := readErasedFixtureFile(t, dir, "package_info.cs")

	for _, want := range []string{
		"internal partial interface embeds_both<T>",      // the embedding interface binds T
		"embeds_both<T> held = new gvalжembeds_both<T>(", // and is named with it
		"internal static nint held(this ж<rctr> Ꮡr)",     // the receiver is the box
		"[1] = new rctrжincr(Ꮡr)",                        // an interface element holds the pointer
		"[Ꮡr] = new rctrжincr(Ꮡr)",                       // a map key and value hold it too
		"any w = Ꮡr",                                     // and an any declaration
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("want %q in main.cs:\n%s", want, mainCs)
		}
	}

	for _, want := range []string{
		"[assembly: GoImplement(typeof(gval<>), typeof(embeds_both<>), Pointer = true)]",
		"[assembly: GoImplement(typeof(wrapped_wrap<>), typeof(peeker<>))]",
		"[assembly: GoImplement(typeof(wrapped_tagged<>), typeof(fmt_package.Stringer))]",
	} {
		if !strings.Contains(packageInfo, want) {
			t.Errorf("want the open record %q in package_info.cs:\n%s", want, packageInfo)
		}
	}

	if strings.Contains(packageInfo, "GoImplement<wrapped_") {
		t.Errorf("a local generic type is recorded closed, over an unbound T:\n%s", packageInfo)
	}
}

// TestLocalTypesOfGenericFunctionsBindEveryParameter pins pair D's lift: a function-local named type of a generic
// function (or of a method of a generic type) is lifted over EVERY type parameter in scope, used or not, since Go
// names it with all of them and makes each instantiation a type of its own. An erased parameter binds what its
// pointer type mentions. A type that mentions such a local type binds them too. A local type of a function WITHOUT
// type parameters lifts exactly as before: bare, binding nothing.
func TestLocalTypesOfGenericFunctionsBindEveryParameter(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	dir := convertErasedFixtureDir(t, "pairdlocals", `package main

func names[K comparable, V any](k K, v V) []any {
	type none struct{ n int }
	type onlyV struct{ v V }
	type vs []V
	type fn func(int) int
	type ier interface{ m() }
	type outer struct{ in none }
	return []any{none{1}, onlyV{v}, vs{v}, fn(nil), (*ier)(nil), outer{}}
}

type box[T any] struct{ v T }

func (b box[T]) local() any {
	type tagged struct{ n int }
	return tagged{1}
}

func erased[P *T, T any](p P) any {
	type holder struct{ n int }
	return holder{}
}

func plain() []any {
	type none struct{ n int }
	type vs []int
	return []any{none{1}, vs{1}}
}

func main() {
	_ = names(1, "s")
	_ = box[int]{}.local()
	_ = erased(new(int))
	_ = plain()
}
`)

	mainCs := readErasedFixtureFile(t, dir, "main.cs")

	for _, want := range []string{
		"internal partial struct names_none<K, V>",     // uses no parameter, binds both
		"internal partial struct names_onlyV<K, V>",    // uses V, binds both
		"internal partial struct names_vs<K, V>",       // a defined slice
		"internal delegate nint names_fn<K, V>(",       // a defined func
		"internal partial interface names_ier<K, V>",   // a local interface
		"internal names_none<K, V> @in;",               // a local type naming another binds them too
		"new names_none<K, V>(1)",                      // and every use names them
		"internal partial struct local_tagged<T>",      // a method of a generic type binds its receiver's
		"internal partial struct erased_holder<T>",     // an erased P binds what *T mentions
		"internal partial struct plain_none /*dyn*/",   // no type parameters: bare, as before
		"internal partial struct plain_vs /*[]nint*/;", // and a defined slice too
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("want %q in main.cs:\n%s", want, mainCs)
		}
	}

	if strings.Contains(mainCs, "erased_holder<P") {
		t.Errorf("an erased parameter is declared on a lift:\n%s", mainCs)
	}
}
