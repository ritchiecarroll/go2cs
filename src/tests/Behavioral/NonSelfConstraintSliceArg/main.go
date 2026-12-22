// A []T argument under a NON-self-referential method-set constraint, where T is ALSO reached outside the slice and is
// instantiated with a pointer (TS readiness class B, tsc's tsbaseline.GetErrorBaseline[T diagnosticwriter.Diagnostic]
// with a compareDiagnostics func(a, b T) int). Go instantiates T as the pointer: the callback receives the caller's
// pointers, a T result IS the caller's pointer, and an element the function stores is stored in the caller's slice.
package main

import (
	"fmt"
	"slices"
	"strings"
)

type Named interface{ Name() string }

type item struct{ n string }

func (i *item) Name() string { return i.n }

func compareItems(a, b *item) int { return strings.Compare(a.n, b.n) }

func wrap(ns ...string) []*item {
	out := make([]*item, len(ns))
	for i, n := range ns {
		out[i] = &item{n}
	}
	return out
}

// tsc's two levels: the outer callee hands T on under the SAME constraint; the inner one clones and sorts.
func join[T Named](xs []T, cmp func(a, b T) int) string {
	return strings.Join(sortedNames(xs, cmp), ",")
}

func sortedNames[T Named](xs []T, cmp func(a, b T) int) []string {
	ys := slices.Clone(xs)
	slices.SortFunc(ys, cmp)
	names := make([]string, len(ys))
	for i, y := range ys {
		names[i] = y.Name()
	}
	return names
}

// T is a direct result beside the []T parameter.
func find[T Named](xs []T, name string) (T, bool) {
	for _, x := range xs {
		if x.Name() == name {
			return x, true
		}
	}
	var zero T
	return zero, false
}

// T is a func result beside the []T parameter, and a direct result.
func firstOr[T Named](xs []T, fallback func() T) T {
	if len(xs) == 0 {
		return fallback()
	}
	return xs[0]
}

// T is a direct parameter beside the []T parameter.
func countLike[T Named](xs []T, like T) int {
	n := 0
	for _, x := range xs {
		if x.Name() == like.Name() {
			n++
		}
	}
	return n
}

// T is reached only through the []T parameter, whose elements the function swaps and stores.
type mover interface{ Move(int) }

func (i *item) Move(d int) { i.n += strings.Repeat("+", d) }

type step struct{ at *int }

func (s step) Move(d int) { *s.at += d }

func reverse[M mover](ms []M) {
	for i, j := 0, len(ms)-1; i < j; i, j = i+1, j-1 {
		ms[i], ms[j] = ms[j], ms[i]
	}
	for i, m := range ms {
		m.Move(i)
	}
}

func reversed[M mover](ms ...M) []M { reverse(ms); return ms }

func store[M mover](ms []M, m M) { ms[0] = m; ms[1].Move(1) }

func main() {
	items := wrap("b", "a")

	// The callback receives the caller's pointers, and the caller's slice keeps its order.
	fmt.Println("join:", join(items, compareItems), len(items), items[0].n)

	// A func literal as the callback.
	fmt.Println("literal:", join(items, func(a, b *item) int { return strings.Compare(b.n, a.n) }))

	// A T result is the caller's pointer: same identity, and a write through it is seen through the slice.
	got, ok := find(items, "a")
	fmt.Println("find:", ok, got == items[1])
	got.n = "a2"
	fmt.Println("write-through:", items[1].n)
	missing, ok := find(items, "zz")
	fmt.Println("missing:", ok, missing == nil)

	// A func result beside the slice: the fallback's own pointer comes back.
	spare := &item{"spare"}
	fmt.Println("firstOr:", firstOr(items, func() *item { return spare }) == items[0], firstOr(nil, func() *item { return spare }) == spare)

	// A direct parameter beside the slice.
	fmt.Println("countLike:", countLike(items, &item{"b"}), countLike(wrap("b", "c", "b"), items[0]))
	stored()
}

// The caller's slice, and a part of it, take the swapped and stored pointers.
func stored() {
	a, b, c := &item{"a"}, &item{"b"}, &item{"c"}
	xs := []*item{a, b, c}
	reverse(xs)
	fmt.Println("reverse:", xs[0] == c, xs[1] == b, xs[2] == a, a.n, b.n, c.n)
	reverse(xs[1:])
	fmt.Println("part:", xs[0] == c, xs[1] == a, xs[2] == b, a.n, b.n, c.n)
	ys := reversed(xs...)
	fmt.Println("spread:", &ys[0] == &xs[0], xs[0] == b, xs[2] == c)
	store(xs, c)
	fmt.Println("store:", xs[0] == c, xs[1].n)
	f := reverse[*item]
	f(xs)
	fmt.Println("value:", xs[0] == c, xs[1] == a, xs[2] == c, c.n)
	reverse[*item](nil)
	i, j := 1, 2
	steps := []step{{&i}, {&j}}
	reverse(steps)
	fmt.Println("struct:", steps[0].at == &j, steps[1].at == &i, i, j)
}
