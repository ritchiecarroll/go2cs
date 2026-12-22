// A generic function that takes a generic interface is called with a concrete value and no type argument: Go infers E
// from the value's methods. The call converts the value to the interface at the inferred type, as one that spells the
// type argument does.
package main

import (
	"fmt"

	"go2cs/InferredInterfaceArgument/seq"
)

type lister[E any] interface{ List() []E }

type box[E any] struct{ items []E }

func (b *box[E]) List() []E { return b.items }

type words struct{ items []string }

func (w *words) List() []string { return w.items }

type pair struct{ a, b int }

func (p pair) List() []int { return []int{p.a, p.b} }

type names []string

func (n names) List() []string { return n }

func count[E any](l lister[E]) int { return len(l.List()) }

func first[E any](l lister[E], fallback E) E { return append(l.List(), fallback)[0] }

func same[E comparable](a, b lister[E]) bool {
	x, y := a.List(), b.List()
	return len(x) == len(y) && len(x) > 0 && x[0] == y[0]
}

// again hands its own parameter's interface on, and wraps a value of its own type parameter.
func again[E any](l lister[E], more ...E) (int, int) { return count(l), count(&box[E]{more}) }

// total takes the sources variadically, at one inferred type.
func total[E any](ls ...lister[E]) (n int) {
	for _, l := range ls {
		n += count(l)
	}
	return n
}

type index[K comparable, V any] struct{ m map[K][]V }

func (x *index[K, V]) put(k K, l lister[V]) { x.m[k] = append(x.m[k], l.List()...) }

func show[E any](l lister[E]) { fmt.Println("deferred", l.List()) }

type cycle struct{ n int }

func (c *cycle) Next() (string, bool) {
	c.n--
	return fmt.Sprint("n", c.n), c.n >= 0
}

func main() {
	b := &box[int]{[]int{1, 2, 3}}
	w := &words{[]string{"a", "b"}}
	p := pair{4, 5}

	fmt.Println(count(b), count(w), count(p), count(names{"x"}), count(&p))
	fmt.Println(count(&box[string]{[]string{"y"}}), count(&words{}), count[int](b))
	fmt.Println(first(b, 9), first(&words{}, "none"), first(p, 9), first(&box[bool]{}, true))
	fmt.Println(same(b, p), same(p, pair{4, 0}), same(w, names{"a", "c"}))
	fmt.Println(again(b, 7, 8))
	fmt.Println(total(b, p, lister[int](p)), total[string](w, names{"q"}))

	x := &index[string, int]{map[string][]int{}}
	x.put("k", b)
	x.put("k", p)
	fmt.Println(x.m)

	// The interface holds the pointer, so a write after the conversion shows.
	defer show(b)
	b.items[0] = 100
	fmt.Println(first(b, 9))

	c := &seq.Counter{End: 3}
	fmt.Println(seq.Collect(c), c.At)
	fmt.Println(seq.Collect(&cycle{2}), seq.Chain(&seq.Counter{End: 2}, c, &seq.Counter{At: 7, End: 9}))
}
