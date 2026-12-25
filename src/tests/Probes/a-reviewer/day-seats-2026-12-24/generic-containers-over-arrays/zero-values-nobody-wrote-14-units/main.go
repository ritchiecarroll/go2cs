// The zero value of a generic struct whose type argument is an unnamed array, wherever a program meets one without
// writing it: a map that has no such key, a made slice, an array, new, a closed channel, a field, a named result.
package main

import "fmt"

type pt [2]int
type pair[K comparable, V any] struct {
	key K
	val V
}
type optional[T any] struct {
	v  T
	ok bool
}
type holder struct {
	p pair[pt, [2]int]
	o optional[[2]int]
}

func zero[T any]() (z T)                         { return }
func miss[K comparable, V any](m map[K]V, k K) V { return m[k] }
func made[T any](n int) []T                      { return make([]T, n) }
func first[T any](s []T) (v T, ok bool) {
	if len(s) == 0 {
		return
	}
	return s[0], true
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
	run("01 a map without the key", func() {
		m := map[string]pair[pt, [2]int]{}
		fmt.Println("01 a map without the key |", m["x"], len(m["x"].val))
	})
	run("02 a declared variable", func() {
		var z pair[pt, [2]int]
		fmt.Println("02 a declared variable |", z, len(z.val), z.val[1])
	})
	run("03 a made slice", func() {
		s := make([]pair[pt, [2]int], 2)
		fmt.Println("03 a made slice |", s, s[1].val[1])
	})
	run("04 an array", func() {
		var a [2]pair[pt, [2]int]
		fmt.Println("04 an array |", a, a[1].val[1])
	})
	run("05 new", func() {
		p := new(pair[pt, [2]int])
		p.val[1] = 7
		fmt.Println("05 new |", *p)
	})
	run("06 a closed channel", func() {
		c := make(chan pair[pt, [2]int])
		close(c)
		v, ok := <-c
		fmt.Println("06 a closed channel |", v, ok)
	})
	run("07 a field", func() {
		var h holder
		h.p.val[0] = 3
		h.o.v[1] = 4
		fmt.Println("07 a field |", h)
	})
	run("08 a composite literal with the field left out", func() {
		p := pair[pt, [2]int]{key: pt{1, 2}}
		o := optional[[2]int]{ok: true}
		fmt.Println("08 a composite literal with the field left out |", p, o, p.val[1], o.v[0])
	})
	run("09 a generic function's named result", func() {
		fmt.Println("09 a generic function's named result |", zero[pair[pt, [2]int]](), zero[optional[[2]int]](), zero[pt](), zero[pair[pt, pt]]())
	})
	run("10 a generic function over a map without the key", func() {
		fmt.Println("10 a generic function over a map without the key |", miss(map[int]pair[pt, [2]int]{}, 1), miss(map[int]optional[[2]int]{}, 1), miss(map[int]pair[pt, pt]{}, 1))
	})
	run("11 a generic function's made slice", func() {
		s := made[pair[pt, [2]int]](2)
		t := made[optional[[2]int]](1)
		fmt.Println("11 a generic function's made slice |", s, t)
	})
	run("12 a generic function's result of nothing found", func() {
		v, ok := first[pair[pt, [2]int]](nil)
		w, ok2 := first[optional[[2]int]](nil)
		fmt.Println("12 a generic function's result of nothing found |", v, ok, w, ok2)
	})
	run("13 a type switch and a comparison", func() {
		var z pair[pt, [2]int]
		var i any = miss(map[int]pair[pt, [2]int]{}, 1)
		_, is := i.(pair[pt, [2]int])
		fmt.Println("13 a type switch and a comparison |", is, i == any(z), z == pair[pt, [2]int]{}, miss(map[int]pair[pt, [2]int]{}, 1) == z)
	})
	run("14 the named array beside it", func() {
		m := map[string]pair[[2]int, pt]{}
		var z optional[pt]
		fmt.Println("14 the named array beside it |", m["x"], z, miss(map[int]optional[pt]{}, 1))
	})
}
