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
