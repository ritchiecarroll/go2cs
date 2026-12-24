// arrayTypeArgZero_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards arrayTypeArgZero.go. A zero value that a type parameter's array type argument would leave short reads
// builtin.GoZero, which panics by name for an array and nothing else; a map miss whose value is seen passes it as the
// miss factory, and one whose value is never seen keeps the plain read (a blank value, a read guarded by ok, or by an
// `ok && x` or `!ok || x` chain whose miss branch does not read it). A concrete instantiation of a generic struct holding its type parameter by value, with an
// unnamed array type argument, is warned at conversion (GO2CS2019), once per instantiation site; a named array, a
// pointer or slice type argument, and a struct that holds the parameter only through a pointer are not.
// ArrayTypeArgZeroRefusals runs the panics.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestArrayTypeArgZero(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/atazero\n\ngo 1.23\n")

	// Line numbers below are asserted: keep the layout.
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type Cell[T any] struct{ V T }

type Ref[T any] struct{ P *T }

type A2 [2]int

type Table[T any] struct{ m map[string]T }

func (t *Table[T]) Zero() T {
	var z T
	return z
}

func (t *Table[T]) Has(k string) bool {
	_, ok := t.m[k]
	return ok
}

func (t *Table[T]) Guarded(k string) T {
	if v, ok := t.m[k]; ok {
		return v
	}
	return t.Zero()
}

func (t *Table[T]) ReadInElse(k string) T {
	if v, ok := t.m[k]; ok {
		return v
	} else {
		return v
	}
}

func main() {
	var a Cell[[2]int]
	b := new(Cell[[2]int])
	var c Cell[A2]
	var d Cell[*[2]int]
	var e Cell[[]int]
	var f Ref[[2]int]
	tab := &Table[[2]int]{}
	println(len(a.V), len(b.V), len(c.V), d.V == nil, e.V == nil, f.P == nil, tab.Has("x"), len(tab.Guarded("x")), len(tab.ReadInElse("x")))
}

type Num interface{ ~int | ~float64 }

type Str interface{ String() string }

type Pair interface{ ~[2]int | ~int }

func numRead[N Num](m map[string]N, k string) (N, Cell[N]) {
	var c Cell[N]
	return m[k], c
}

func strCell[S Str]() Cell[S] {
	var c Cell[S]
	return c
}

func anyCell[V any]() Cell[V] {
	var c Cell[V]
	return c
}

func pairRead[P Pair](m map[string]P, k string) P {
	return m[k]
}

type CTable[T comparable] struct{ m map[string]T }

func (t *CTable[T]) NotOkOr(k string, x T) bool {
	if v, ok := t.m[k]; !ok || v != x {
		return false
	}
	return true
}

func (t *CTable[T]) NotOkReads(k string, x T) T {
	if v, ok := t.m[k]; !ok {
		return v
	}
	return x
}

func (t *CTable[T]) OkAnd(k string, x T) bool {
	if v, ok := t.m[k]; ok && v == x {
		return true
	}
	return false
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

	stderr := captureStderr(t, func() {
		if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
			t.Fatalf("ConvertModule: %v", err)
		}
	})

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "atazero", "main.cs"))

	t.Run("zero sites", func(t *testing.T) {
		for _, want := range []string{
			"T z = builtin.GoZero<T>();",
			"var (_, ok) = t.m[k, ꟷ];",
			"var (v, ok) = t.m[k, ꟷ].ΔCopy(); if (ok) {",
			"var (v, ok) = t.m[k, builtin.GoZero<T>, ꟷ].ΔCopy(); if (ok) {",
		} {
			if !strings.Contains(mainCs, want) {
				t.Errorf("main.cs lacks %q:\n%s", want, mainCs)
			}
		}

		if strings.Contains(mainCs, "() => builtin.GoZero<") || strings.Contains(mainCs, "GoArrayZero.Unsized") {
			t.Errorf("a miss factory is a lambda, or a zero reads the retired GoArrayZero.Unsized:\n%s", mainCs)
		}
	})

	// `!ok || x` reaches its then-branch on a miss and runs x only on a hit, so x may read the value and the body may
	// not (maps.Equal's shape); `ok && x` is the mirror, its else reached on a miss.
	t.Run("short-circuit guards", func(t *testing.T) {
		for _, want := range []string{
			"var (v, ok) = t.m[k, ꟷ]; if (!ok || ",
			"var (v, ok) = t.m[k, builtin.GoZero<T>, ꟷ].ΔCopy(); if (!ok) {",
			"var (v, ok) = t.m[k, ꟷ]; if (ok && ",
		} {
			if !strings.Contains(mainCs, want) {
				t.Errorf("main.cs lacks %q:\n%s", want, mainCs)
			}
		}
	})

	// A type parameter whose constraint admits no unnamed array (a union of non-array terms, a method) needs no test;
	// `any` and a union with an array term do.
	t.Run("constraints that admit an array", func(t *testing.T) {
		for _, want := range []string{"builtin.GoZero<Cell<V>, V>()", "m[k, () => GoArrayZero.Of<P>(2)]"} {
			if !strings.Contains(mainCs, want) {
				t.Errorf("main.cs lacks %q:\n%s", want, mainCs)
			}
		}

		for _, unwanted := range []string{"GoZero<N>", "GoZero<Cell<N>, N>", "GoZero<Cell<S>, S>"} {
			if strings.Contains(mainCs, unwanted) {
				t.Errorf("main.cs tests a type parameter whose constraint admits no array, %q:\n%s", unwanted, mainCs)
			}
		}
	})

	t.Run("concrete instantiations", func(t *testing.T) {
		var warnings []string

		for _, line := range strings.Split(stderr, "\n") {
			if strings.Contains(line, "GO2CS2019") {
				warnings = append(warnings, line)
			}
		}

		// Lines 37 and 38 instantiate Cell with [2]int; line 39 (a named array), 40 (a pointer), 41 (a slice) and
		// 42 (a struct holding the parameter through a pointer) are not short.
		for _, want := range []string{"main.go(37,", "main.go(38,"} {
			found := false

			for _, warning := range warnings {
				found = found || strings.Contains(warning, want) && strings.Contains(warning, "the type argument [2]int is an array")
			}

			if !found {
				t.Errorf("no GO2CS2019 warning at %s; stderr held:\n%s", want, stderr)
			}
		}

		if len(warnings) != 2 {
			t.Errorf("want exactly 2 GO2CS2019 warnings, got %d:\n%s", len(warnings), strings.Join(warnings, "\n"))
		}
	})
}

// A `p := new(T)` whose next statement is `*p = x` emits one box built from x, so the zero @new<T>() would refuse for an
// array type argument is never built. The pairing declines when x reads p, when a statement comes between, when x's
// type is not T, and when T's zero needs no test at all.
func TestUnsizedNewStore(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/newstore\n\ngo 1.23\n")

	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type Box[T any] struct {
	n int
	v T
}

func (b *Box[T]) Kept() *T {
	kept := new(T)
	*kept = b.v
	return kept
}

func (b *Box[T]) Fresh(f func() T) *T {
	fresh := new(T)
	*fresh = f()
	return fresh
}

func (b *Box[T]) Paired(v T) *T {
	paired := new(T)
	*paired = v
	return paired
}

func (b *Box[T]) ReadsP(f func(*T) T) *T {
	readsP := new(T)
	*readsP = f(readsP)
	return readsP
}

func (b *Box[T]) Apart(v T) *T {
	apart := new(T)
	b.n++
	*apart = v
	return apart
}

func (b *Box[T]) OtherType(v *T) **T {
	otherType := new(*T)
	*otherType = v
	return otherType
}

func concrete() *int {
	concrete := new(int)
	*concrete = 1
	return concrete
}

// A function that carries an array-dims companion, since it is called with an array. The companion's zero stood in front
// of the pair, so the box held a zero and the store was dropped: every caller read a zero, the int one too.
func carried[T any](v T) *T {
	carried := new(T)
	*carried = v
	return carried
}

func apart[T any](v T) *T {
	free := new(T)
	println()
	*free = v
	return free
}

func main() {
	b := &Box[[2]int]{}
	println(len(*b.Paired([2]int{1, 2})), len(*b.Apart([2]int{3, 4})), *concrete())
	println(len(*carried([2]int{1, 2})), *carried(5), len(*apart([2]int{1, 2})))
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

	captureStderr(t, func() {
		if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
			t.Fatalf("ConvertModule: %v", err)
		}
	})

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "newstore", "main.cs"))

	for _, want := range []string{
		"var paired = Ꮡ(v.ΔCopy());", // a copy, as the store writes one: v or what it was read from can change later
		"var kept = Ꮡ(b.v.ΔCopy());",
		"var fresh = Ꮡ(f());",
		"var readsP = @new<T>();",
		"var apart = @new<T>();",
		"apart.ValueSlot = v", // v.ΔCopy() at the union with P2's G1 (an extra copy after the entry copy; post-.5)
		"var concrete = @new<nint>();",
		"concrete.Value = 1;",
		"static ж<T> carried<T, Tᴀ>(T v)",
		"var carried = Ꮡ(v.ΔCopy());",
		"var free = GoArrayZero.New<T, Tᴀ>();",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("main.cs lacks %q:\n%s", want, mainCs)
		}
	}

	if strings.Contains(mainCs, "paired.ValueSlot") {
		t.Errorf("the paired store is emitted as well as folded into the box:\n%s", mainCs)
	}
}

// TestNamedResultOverwrittenFirst holds namedResultInitializer to its rule: a named result whose zero would refuse for an
// array type argument builds none when the first statement overwrites it unread, and keeps it in every other shape.
func TestNamedResultOverwrittenFirst(t *testing.T) {
	mainCs := convertTypeParamArrayProbe(t, "namedoverwritten", `package main

type C[V any] struct{ m map[string]V }

func (c *C[V]) First(k string) (first V, ok bool)      { first, ok = c.m[k]; return }
func (c *C[V]) Later(k string) (later V, ok bool)      { ok = true; later = c.m[k]; return }
func (c *C[V]) Maybe(k string) (maybe V)               { if k != "" { maybe = c.m[k] }; return }
func (c *C[V]) Reads(f func(V) V) (reads V)            { reads = f(reads); return }
func (c *C[V]) Defers(k string) (defers V)             { defers = c.m[k]; defer func() { recover() }(); return }
func (c *C[V]) Plain(k string) (n int)                 { n = len(c.m); return }

func main() {
	c := &C[[2]int]{m: map[string][2]int{"a": {1, 2}}}
	c.First("a")
	c.Later("a")
	c.Maybe("a")
	c.Reads(func(v [2]int) [2]int { return v })
	c.Defers("a")
	c.Plain("a")
}
`)

	for _, want := range []string{
		"V first = default!;",
		"V later = builtin.GoZero<V>();",
		"V maybe = builtin.GoZero<V>();",
		"V reads = builtin.GoZero<V>();",
		"V defers = builtin.GoZero<V>();",
		"nint n = default;",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("missing %s", want)
		}
	}

	if t.Failed() {
		t.Log(mainCs)
	}
}

// TestAConstraintReachedTwiceAdmitsAnArray: labeled is in narrow itself and in sized, which narrow embeds. The walk over the
// constraint took its set of visited interfaces for an answer, so labeled admitted no array the second time and `w := v`
// shared v's array, without a message. An interface with type terms that is reached twice still admits none. The row
// GenericBodyArrayCopies (constraint.go) has the copies beside go run.
func TestAConstraintReachedTwiceAdmitsAnArray(t *testing.T) {
	mainCs := convertTypeParamArrayProbe(t, "reachedtwice", `package main

type labeled interface{ Label() string }
type sized interface {
	labeled
	Size() int
}
type narrow interface {
	sized
	labeled
}
type integers interface{ ~int | ~int8 }
type numbers interface {
	integers
	interface{ integers }
}
type coords [2]int

func (c coords) Label() string { return "at" }
func (c coords) Size() int     { return c[0] }

func keep[S narrow](v S, change func(*S)) S { w := v; change(&w); return v }
func plain[N numbers](n N) N                { m := n; m++; return m }

func main() {
	keep(coords{1, 2}, func(c *coords) { c[0]++ })
	plain(3)
}
`)

	if !strings.Contains(mainCs, "heap<S>(v.ΔCopy(), out") {
		t.Errorf("w := v must copy the array:\n%s", mainCs)
	}

	if strings.Contains(mainCs, "n.ΔCopy()") {
		t.Errorf("a number needs no copy:\n%s", mainCs)
	}
}

// TestConstraintLengthStaysWithItsOwnStruct pins that the length a constraint names, `[K ~[4]byte]`, sizes a K and the field of a
// struct that declares its own parameter so, and that the zero of another generic struct holding a K keeps its stop by name: its
// field is declared with a parameter that names no length, and was an array of length 0 with no message.
func TestConstraintLengthStaysWithItsOwnStruct(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/lenzero\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "zero.go"), `package lenzero

type pair[A, B any] struct {
	a A
	b B
}

type set[K ~[4]byte] struct{ last K }

func inPair[K ~[4]byte]()  { var v pair[K, int]; _ = v }
func nested[K ~[4]byte]()  { var v pair[pair[K, int], int]; _ = v }
func miss[K ~[4]byte]() pair[K, int] { m := map[int]pair[K, int]{}; return m[1] }

func bare[K ~[4]byte]()   { var v K; _ = v }
func inSet[K ~[4]byte]()  { var v set[K]; _ = v }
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

	text := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "lenzero", "zero.cs"))

	for _, want := range []string{
		"pair<K, nint> v = builtin.GoZero<pair<K, nint>, K>();",
		"pair<pair<K, nint>, nint> v = builtin.GoZero<pair<pair<K, nint>, nint>, K>();",
		"K v = GoArrayZero.Of<K>(4);",
		"set<K> v = new();",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("zero.cs is missing\n  %s\n%s", want, text)
		}
	}
}
