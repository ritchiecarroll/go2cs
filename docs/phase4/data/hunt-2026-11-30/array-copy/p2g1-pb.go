package main

import (
	"fmt"
	"iter"
)

// 1: a goto brings control back to a read after a call
func again[T comparable](x T, mut func(), want T) (n int) {
	i := 0
loop:
	if x == want {
		n++
	}
	if i < 1 {
		i++
		mut()
		goto loop
	}
	return
}

// 2: iterators
func vals[T any](s []T) iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, v := range s {
			if !yield(v) {
				return
			}
		}
	}
}

func firstOf[T any](seq iter.Seq[T]) T {
	for v := range seq {
		return v
	}
	var z T
	return z
}

func collect[T any](seq iter.Seq[T]) (out []T) {
	for v := range seq {
		out = append(out, v)
	}
	return
}

// 3: concrete forms of the binds, for comparison
func cCommaOk(m map[string][2]int, k string) [2]int { v, ok := m[k]; _ = ok; return v }
func cAssert(a any) [2]int                          { v := a.([2]int); return v }
func cSwitch(a any) [2]int {
	switch v := a.(type) {
	case [2]int:
		return v
	}
	return [2]int{}
}

// 4: a method argument after the last read
type rec[T any] struct{ last T }

func (r *rec[T]) set(v T, n int)                      { r.last = v }
func viaMethod[T any](r *rec[T], x T, mut func() int) { r.set(x, mut()) }

// 5: a function value argument after the last read
func viaFunc[T any](f func(T, int) T, x T, mut func() int) T { return f(x, mut()) }

// 6: later operand of && after a call that takes the last read
func keep[T any](dst *T, x T) bool                    { *dst = x; return true }
func viaAnd[T any](dst *T, x T, mut func() bool) bool { return keep(dst, x) && mut() }

func main() {
	a := [2]int{1, 2}
	fmt.Println(again(a, func() { a[0] = 9 }, [2]int{1, 2}), a)

	s := [][2]int{{1, 2}, {3, 4}}
	f := firstOf(vals(s))
	f[0] = 9
	c := collect(vals(s))
	c[1][0] = 8
	for v := range vals(s) {
		v[1] = 7
	}
	fmt.Println(s, f, c)

	m := map[string][2]int{"a": {1, 2}}
	r1 := cCommaOk(m, "a")
	r1[0] = 9
	var ia any = [2]int{1, 2}
	r2 := cAssert(ia)
	r2[0] = 9
	r3 := cSwitch(ia)
	r3[0] = 8
	fmt.Println(m, ia, r1, r2, r3)

	b := [2]int{1, 2}
	var r rec[[2]int]
	viaMethod(&r, b, func() int { b[0] = 9; return 0 })
	fmt.Println(r.last, b)

	d := [2]int{1, 2}
	fmt.Println(viaFunc(func(v [2]int, n int) [2]int { return v }, d, func() int { d[0] = 9; return 0 }), d)

	e := [2]int{1, 2}
	var dst [2]int
	viaAnd(&dst, e, func() bool { e[0] = 9; return true })
	fmt.Println(dst, e)
}
