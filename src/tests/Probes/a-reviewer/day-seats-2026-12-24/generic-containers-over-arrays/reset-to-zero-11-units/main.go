// A value reset to its zero in generic code: x = T{}, *p = T{}, a slot of a slice, where the value holds an array.
package main

import "fmt"

type pt [2]int
type rec struct {
	sum  [2]int
	name string
}
type pair[K comparable, V any] struct {
	key K
	val V
}
type optional[T any] struct {
	v  T
	ok bool
}

func mkp[K comparable, V any](k K, v V) pair[K, V] { return pair[K, V]{k, v} }
func some[T any](v T) optional[T]                  { return optional[T]{v, true} }

func (o *optional[T]) Take() (v T) {
	v = o.v
	*o = optional[T]{}
	return
}

func (o *optional[T]) Reset() { *o = optional[T]{} }

func cleared[T any](o optional[T]) optional[T] {
	o = optional[T]{}
	return o
}

func resetPair[K comparable, V any](p *pair[K, V]) { *p = pair[K, V]{} }

func unit[T any](label string, a, b T) {
	o := some(a)
	p := o
	o = optional[T]{}
	t := p.Take()
	q := some(b)
	q.Reset()
	s := []optional[T]{some(a), some(b)}
	s[0] = optional[T]{}
	s[1] = s[0]
	arr := [2]optional[T]{some(a), some(b)}
	arr[1] = optional[T]{}
	w := some(a)
	w = some(b)
	w = cleared(w)
	fmt.Println(label, "| o", o, "| p", p, "| t", t, "| q", q, "| s", s, "| arr", arr, "| w", w)
}

func pairUnit[K comparable, V any](label string, k K, v V) {
	p := mkp(k, v)
	q := p
	p = pair[K, V]{}
	r := mkp(k, v)
	resetPair(&r)
	s := []pair[K, V]{mkp(k, v), mkp(k, v)}
	s[0] = pair[K, V]{}
	fmt.Println(label, "| p", p, "| q", q, "| r", r, "| s", s)
}

func run(label string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(label, "| STOPPED:", r)
		}
	}()
	f()
}

func main() {
	run("01 optional[pair[pt, [2]int]]", func() {
		unit("01 optional[pair[pt, [2]int]]", mkp(pt{5, 0}, [2]int{1, 2}), mkp(pt{6, 0}, [2]int{3, 4}))
	})
	run("02 optional[pair[pt, pt]]", func() { unit("02 optional[pair[pt, pt]]", mkp(pt{5, 0}, pt{1, 2}), mkp(pt{6, 0}, pt{3, 4})) })
	run("03 optional[pair[[2]int, string]]", func() {
		unit("03 optional[pair[[2]int, string]]", mkp([2]int{5, 0}, "a"), mkp([2]int{6, 0}, "b"))
	})
	run("04 optional[rec]", func() { unit("04 optional[rec]", rec{[2]int{1, 2}, "a"}, rec{[2]int{3, 4}, "b"}) })
	run("05 optional[pt]", func() { unit("05 optional[pt]", pt{1, 2}, pt{3, 4}) })
	run("06 optional[[2]int]", func() { unit("06 optional[[2]int]", [2]int{1, 2}, [2]int{3, 4}) })
	run("07 optional[optional[[2]int]]", func() {
		unit("07 optional[optional[[2]int]]", some([2]int{1, 2}), some([2]int{3, 4}))
	})
	run("08 pair[pt, [2]int]", func() { pairUnit("08 pair[pt, [2]int]", pt{5, 0}, [2]int{1, 2}) })
	run("09 pair[[2]int, pt]", func() { pairUnit("09 pair[[2]int, pt]", [2]int{5, 0}, pt{1, 2}) })
	run("10 pair[pt, rec]", func() { pairUnit("10 pair[pt, rec]", pt{5, 0}, rec{[2]int{1, 2}, "a"}) })
	run("11 pair[string, pair[pt, [2]int]]", func() {
		pairUnit("11 pair[string, pair[pt, [2]int]]", "k", mkp(pt{5, 0}, [2]int{1, 2}))
	})
}
