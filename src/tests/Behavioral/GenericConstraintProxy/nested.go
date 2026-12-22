// A constraint whose type argument holds a type parameter inside another type (`into[[]K]`).
package main

import "fmt"

type into[K any] interface{ Into(K) K }

type many []int

func (m many) Into(k []int) []int { return append(k, m...) }

func nested[K any, T into[[]K]](v T, k []K) []K { return v.Into(k) }

type word string

func (w word) Merge(all []word) word {
	for _, x := range all {
		w += x
	}

	return w
}

type merger[T any] interface{ Merge([]T) T }

type folder[M any] interface{ Fold(map[string]M) int }

type tally int

func (t tally) Fold(m map[string]tally) int {
	n := int(t)

	for _, v := range m {
		n += int(v)
	}

	return n
}

func merge[T merger[T]](first T, rest ...T) T { return first.Merge(rest) }

func fold[T folder[T]](v T) int { return v.Fold(map[string]T{"a": v, "b": v}) }

type listed[E any] interface{ Each() []E }

type ints struct{ n int }

func (i ints) Each() [][]int { return [][]int{{i.n}, {i.n + 1}} }

func flat[E any, L listed[[]E]](l L) (out []E) {
	for _, part := range l.Each() {
		out = append(out, part...)
	}

	return out
}

type crate struct{ n int }

func (b *crate) Into(k int) int   { return b.n + k }
func (b *crate) Each() [][]string { return [][]string{{"b"}, {"c"}} }

func ptr[K any, T into[K]](v T, k K) K { return v.Into(k) }

type holder[E any, L listed[[]E]] struct{ l L }

func (h holder[E, L]) first() E { return h.l.Each()[0][0] }

func nestedArguments() {
	fmt.Println(nested(many{2}, []int{1}), merge(word("a"), "b", "c"), fold(tally(4)))
	fmt.Println(flat[int](ints{5}), flat[string](&crate{1}), ptr(&crate{7}, 1))
	fmt.Println(holder[int, ints]{ints{3}}.first(), holder[string, *crate]{&crate{3}}.first())
}
