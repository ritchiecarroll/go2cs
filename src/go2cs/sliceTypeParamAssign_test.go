// sliceTypeParamAssign_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestSliceIntoTypeParameterIsWrapped holds one emission for each way a []E reaches a type parameter over it, and the
// neighbors that take no wrap: a value that has the parameter's type already, and a slice of a concrete type. The
// behavioral row SliceIntoTypeParameter runs the shapes.
func TestSliceIntoTypeParameterIsWrapped(t *testing.T) {
	dir := convertKnownIssueFixture(t, "example.com/slicewrap", map[string]string{"main.go": `package main

type ints []int

type holder[S ~[]E, E any] struct{ value S }

func assign[S ~[]E, E any](in []E, out *S) { *out = in }

func declare[S ~[]E, E any](in []E) int { var s S = in; return len(s) }

func give[S ~[]E, E any](in []E) S { return in }

func literal[S ~[]E, E any](in []E) holder[S, E] { return holder[S, E]{value: in} }

func fetch[E any](in []E) ([]E, error) { return in, nil }

func forward[S ~[]E, E any](in []E) (S, error) { return fetch(in) }

func convert[S ~[]E, E any](in []E) S { return S(in) }

func own[S ~[]E, E any](s S) S { t := s; return t }

func grow[S ~[]E, E any](s S, e E) S { return append(s, e) }

func plain(in []int) ints { return in }

func main() {
	in := []int{1}
	var out ints
	assign(in, &out)
	forwarded, _ := forward[ints](in)
	println(declare[ints](in), len(give[ints](in)), len(literal[ints](in).value), len(forwarded), len(convert[ints](in)),
		len(own(out)), len(grow(out, 2)), len(plain(in)))
}
`})
	main := readGenerated(t, filepath.Join(dir, "main.cs"))

	for _, arm := range []struct{ name, want string }{
		{"an assignment through a pointer", "@out = S.Wrap(@in);"},
		{"a declaration", "S s = S.Wrap(@in);"},
		{"a return", "{ return S.Wrap(@in); }"},
		{"a composite literal's field", "new holder<S, E>(value: S.Wrap(@in))"},
		{"a tuple forwarded from a call", "return (S.Wrap("},
	} {
		if !strings.Contains(main, arm.want) {
			t.Errorf("%s: missing %q\n%s", arm.name, arm.want, main)
		}
	}

	// give and convert are one text: Go's conversion says no more than its assignment does.
	if n := strings.Count(main, "{ return S.Wrap(@in); }"); n != 2 {
		t.Errorf("return S.Wrap(@in) appears %d times, want 2 (give and convert)\n%s", n, main)
	}

	if n := strings.Count(main, ".Wrap("); n != 6 {
		t.Errorf("%d wraps, want 6: one for each position, none for own, grow and plain\n%s", n, main)
	}
}

// TestInferredInterfaceArgumentIsConverted holds the conversion of a pointer passed where a generic function takes a
// generic interface whose type argument Go infers from the pointer's methods. The call that spells the argument
// converts to the same adapter. The behavioral row InferredInterfaceArgument runs the shapes.
func TestInferredInterfaceArgumentIsConverted(t *testing.T) {
	dir := convertKnownIssueFixture(t, "example.com/inferred", map[string]string{"main.go": `package main

type lister[E any] interface{ List() []E }

type box[E any] struct{ items []E }

func (b *box[E]) List() []E { return b.items }

type words struct{ items []string }

func (w *words) List() []string { return w.items }

func count[E any](l lister[E]) int { return len(l.List()) }

func main() {
	println(count(&box[int]{}), count(&words{}), count[int](&box[int]{}))
}
`})
	main := readGenerated(t, filepath.Join(dir, "main.cs"))

	for _, arm := range []struct{ name, want string }{
		{"a generic type's pointer", "count(new boxжlister<nint>("},
		{"a pointer to a type with no parameter", "count(new wordsжlister("},
		{"the call that spells its argument", "count<nint>(new boxжlister<nint>("},
	} {
		if !strings.Contains(main, arm.want) {
			t.Errorf("%s: missing %q\n%s", arm.name, arm.want, main)
		}
	}
}

// Known issue "A map or a channel assigned to a type parameter over it does not compile": golib has the static factory
// a type parameter needs for slices (ISliceWrap) and none for maps and channels, so the value is written as it is
// (CS0029) and a conversion as a cast (CS0030). A map read back by assignment converts (AsMap) and is not part of it.
func TestMapAndChannelIntoTypeParameterKnownIssue(t *testing.T) {
	dir := convertKnownIssueFixture(t, "example.com/mapinto", map[string]string{"main.go": `package main

func give[M ~map[K]V, K comparable, V any](in map[K]V) M { return in }

func convert[M ~map[K]V, K comparable, V any](in map[K]V) M { return M(in) }

func back[M ~map[K]V, K comparable, V any](m M) map[K]V { return m }

func plain[M ~map[K]V, K comparable, V any](m M) map[K]V { return (map[K]V)(m) }

func open[C ~chan E, E any](in chan E) C { return in }

func openConv[C ~chan E, E any](in chan E) C { return C(in) }

func shut[C ~chan E, E any](c C) chan E { return c }

func main() {
	in := map[string]int{"a": 1}
	println(len(give[map[string]int](in)), len(convert[map[string]int](in)), len(back(in)), len(plain(in)))
	ch := make(chan int, 1)
	println(cap(open[chan int](ch)), cap(openConv[chan int](ch)), cap(shut(ch)))
}
`})
	main := readGenerated(t, filepath.Join(dir, "main.cs"))

	for _, arm := range []struct{ name, want string }{
		{"a map or a channel returned as the parameter", "{ return @in; }"},
		{"a map converted to the parameter", "{ return (M)@in; }"},
		{"a channel converted to the parameter", "{ return (C)@in; }"},
		{"the parameter returned as the plain channel", "{ return c; }"},
		{"the parameter converted to the plain map", "{ return (map<K, V>)(m); }"},
		{"the parameter returned as the plain map, which builds", "{ return m.AsMap(); }"},
	} {
		if !strings.Contains(main, arm.want) {
			t.Errorf("%s: missing %q. If the shape converts now, retire this pin and docs/KnownIssues.md "+
				"#a-map-or-a-channel-assigned-to-a-type-parameter-over-it-does-not-compile together\n%s", arm.name, arm.want, main)
		}
	}
}

// TestGenericSamePackageImplements holds the records a package writes for its pairs with a generic side
// (recordSamePackageGenericImplements), one for each shape, and the pairs it leaves out. The behavioral row
// GenericHomePairs runs the shapes. Maps is Known issue "Another package's generic type as a type argument, under an
// interface at an argument built from its parameters": if it is recorded, give it a row and retire that entry.
func TestGenericSamePackageImplements(t *testing.T) {
	dir := convertKnownIssueFixture(t, "example.com/homepairs", map[string]string{
		"main.go": `package main

import "example.com/homepairs/lib"

func main() { println(lib.Call(lib.P{})) }
`,
		"lib/lib.go": `package lib

type Plain interface{ Name() string }

type Merger[E any] interface{ Merge(a, b E) E }

type Mover[A, B any] interface {
	To(a A) B
	From(b B) A
}

type P struct{}

func (P) Name() string { return "P" }

type M struct{}

func (M) Merge(a, b int) int { return a + b }

type G[K comparable] struct{ K K }

func (G[K]) Name() string { return "G" }

type Last[E any] struct{}

func (Last[E]) Merge(a, b E) E { return b }

type Swap[A, B any] struct {
	a A
	b B
}

func (s Swap[A, B]) To(b B) A { return s.a }

func (s Swap[A, B]) From(a A) B { return s.b }

// Uneven fixes E to two types, so it satisfies no Merger.
type Uneven struct{}

func (Uneven) Merge(a int, b string) int { return a }

// OnPointer satisfies Plain by its pointer only.
type OnPointer[K comparable] struct{ K K }

func (*OnPointer[K]) Name() string { return "pointer" }

type Maps[K comparable, V any] struct{}

func (Maps[K, V]) Merge(a, b map[K]V) map[K]V { return b }

func Call[T Plain](t T) string { return t.Name() }
`})
	info := readGenerated(t, filepath.Join(dir, "lib", "package_info.cs"))

	for _, record := range []string{
		"[assembly: GoImplement<P, Plain>]",
		"[assembly: GoImplement<M, Merger<nint>>]",
		"[assembly: GoImplement(typeof(G<>), typeof(Plain))]",
		"[assembly: GoImplement(typeof(Last<>), typeof(Merger<>))]",
		"[assembly: GoImplement(typeof(Swap<,>), typeof(Mover<,>), InterfaceArguments = new[] { 1, 0 })]",
	} {
		if !strings.Contains(info, record) {
			t.Errorf("missing %s\n%s", record, info)
		}
	}

	for _, absent := range []string{"GoImplement<Uneven", "typeof(OnPointer<", "typeof(Maps<", "GoImplement<Maps"} {
		if strings.Contains(info, absent) {
			t.Errorf("a pair that this package cannot state is recorded: %s\n%s", absent, info)
		}
	}
}
