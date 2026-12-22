package main

import "fmt"

type byKey[T any] func(a, b T) bool

func numbered(n int) *node { return &node{n: n} }
func seventh() *node       { return numbered(7) }

func madeBefore[T Lesser[T]](made func() T, v T) bool { return made().Less(v) }

func visit[T Lesser[T]](f func(T), a, b T) {
	if a.Less(b) {
		f(a)
	}
	f(b)
}

func pick[T Lesser[T]](less byKey[T], a, b T) T {
	if less(a, b) != a.Less(b) {
		return a
	}
	return b
}

func always[T Lesser[T]](v T) func() T { return func() T { return v } }

func lowest[T Lesser[T]](makers ...func() T) (low T) {
	for i, made := range makers {
		if v := made(); i == 0 || v.Less(low) {
			low = v
		}
	}
	return
}

func lower[T Lesser[T]](p *T, v T) {
	if v.Less(*p) {
		*p = v
	}
}

// funcs passes func literals, functions and method expressions over the pointer, and takes the generics as values.
func funcs() {
	fmt.Println(madeBefore(func() *node { return numbered(1) }, numbered(2)), madeBefore(seventh, numbered(2)))
	before := madeBefore[*node]
	fmt.Println(before(func() *node { return numbered(3) }, numbered(2)), before(seventh, numbered(9)))

	total := 0
	visit(func(v *node) { total += v.n; v.n++ }, numbered(1), numbered(2))
	visitor := visit[*node]
	visitor(func(v *node) { total += 10 * v.n }, numbered(1), numbered(2))
	fmt.Println(total)

	a, b := numbered(4), numbered(5)
	fmt.Println(pick(func(x, y *node) bool { return x.n > y.n }, a, b) == a, pick((*node).Less, a, b) == b)
	fmt.Println(always(a)() == a, always[*node](b)() == b, lowest(seventh, func() *node { return b }, always(a)) == a)

	lower(&b, a)
	set := lower[*node]
	set(&a, numbered(0))
	fmt.Println(a.n, b.n)

	sorter, kept, minimum := sortAll[*node], keep[*node], last[*node]
	s := kept(numbered(2), numbered(1))
	sorter(s)
	fmt.Println(s[0].n, s[1].n, minimum(s[0], s...) == s[1])
}
