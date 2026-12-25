package main

import (
	"fmt"
	"slices"
)

type E struct{}

type D []struct{}

func all[T any](n string, one T) {
	var s []T
	fmt.Println(n, "a", s[:0] == nil, s[0:] == nil, s[0:0:0] == nil, s[:] == nil, append(s) == nil, append(s, s...) == nil, append([]T(nil), []T{}...) == nil)
	e := []T{}
	fmt.Println(n, "b", e == nil, e[:0] == nil, e[0:0:0] == nil, append(e) == nil, append(s, e...) == nil, append(e, s...) == nil)
	t := append(s, one)
	fmt.Println(n, "c", t == nil, len(t), t[:0] == nil, t[1:] == nil, len(t[1:]), cap(t[1:]) >= 0)
	m := make([]T, 3, 5)
	fmt.Println(n, "d", m == nil, len(m), cap(m), len(m[:5]), m[3:3] == nil, m[5:5] == nil, len(m[1:]), cap(m[1:]), cap(m[1:2:3]))
	fmt.Println(n, "e", slices.Clone(s) == nil, slices.Clone(e) == nil, slices.Clip(s) == nil, slices.Clip(e) == nil, slices.Grow(s, 0) == nil, slices.Delete(m, 0, 3) == nil, slices.Concat(s, s) == nil, slices.Concat(e, e) == nil)
	var arr [4]T
	a := arr[:]
	fmt.Println(n, "f", a == nil, len(a[2:]), cap(a[2:]), a[4:] == nil, len(arr[1:3]), cap(arr[1:3]))
	c := copy(m, a)
	fmt.Println(n, "g", c, copy(m, s), copy(s, m), copy(m[1:], m))
	clear(m)
	var any1 any = s
	_, ok := any1.([]T)
	fmt.Println(n, "h", ok, any1 == nil, any1.([]T) == nil, any1.([]T)[:0] == nil)
	fmt.Printf("%s i %#v %#v %v\n", n, s[:0], e[:0], m)
	func() {
		defer func() { fmt.Println(n, "j", recover()) }()
		k := 1
		_ = s[:k]
	}()
	func() {
		defer func() { fmt.Println(n, "k", recover()) }()
		k := 6
		_ = m[:k]
	}()
	func() {
		defer func() { fmt.Println(n, "l", recover()) }()
		k := 3
		_ = m[k]
	}()
	x := s
	for range 3 {
		x = append(x, one)
	}
	fmt.Println(n, "m", len(x), cap(x) >= 3, len(x[:2]), x[:0] == nil)
}

func main() {
	all("struct{}", struct{}{})
	all("E", E{})
	all("int", 1)
	all("array0", [0]int{})
	all("nested", struct{ A, B struct{} }{})
	var d D
	fmt.Println(d == nil, d[:0] == nil, d[0:0:0] == nil, append(d) == nil, append(d, struct{}{}) == nil, len(append(d, struct{}{}, struct{}{})[1:]))
	var s []struct{}
	fmt.Println(s[:0] == nil, s[0:0:0] == nil, append(s, s...) == nil, s[:] == nil, s[0:] == nil)
	s = make([]struct{}, 0)
	fmt.Println(s[:0] == nil, s[0:0:0] == nil, append(s, s...) == nil, s[:] == nil, s[0:] == nil)
	z := [3]struct{}{}
	fmt.Println(z[3:] == nil, len(z[1:]), cap(z[1:2]))
}
