package main

import (
	"fmt"
	"reflect"
	"slices"
	"sort"
)

type P [2]int
type S struct {
	A [3]byte
	N int
	Q *int
}
type D struct {
	S
	M [2][2]string
}
type G[T any] struct{ V T }
type L [][2]int

func try(n string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", r)
		}
	}()
	f()
}

func full[T any](n string, s []T) {
	c := s[:cap(s)]
	fmt.Println(n, len(s), cap(s), c)
}

func grow[T any](s []T, n int) []T { return append(s, make([]T, n)...) }
func add[T any](s []T, v ...T) []T { return append(s, v...) }
func one[T any](s []T, v T) []T    { return append(s, v) }

var keep any

func main() {
	try("plain", func() {
		var s [][2]int
		s = append(s, [2]int{1, 2}, [2]int{3, 4}, [2]int{5, 6})
		s = append(s, [2]int{7, 8})
		full("plain", s)
		c := s[:cap(s)]
		c[len(c)-1][1] = 9
		c[len(c)-2][0]++
		fmt.Println(c, c[4] == [2]int{})
	})
	try("indep", func() {
		s := append([][2]int{{1, 1}, {2, 2}, {3, 3}}, [2]int{4, 4})
		c := s[:cap(s)]
		c[4][0] = 1
		c[5][0] = 2
		fmt.Println(c)
		s = append(s, [2]int{8, 8})
		fmt.Println(c, len(s))
		d := append(s[:2], [2]int{0, 7})
		fmt.Println(c, d)
	})
	try("named", func() {
		var s []P
		s = one(s, P{1, 2})
		s = one(s, P{1, 2})
		s = one(s, P{1, 2})
		full("named", s)
		s = grow([]P(nil), 3)
		full("named2", s)
	})
	try("struct", func() {
		var s []S
		for i := range 5 {
			s = append(s, S{N: i})
		}
		full("struct", s)
		c := s[:cap(s)]
		c[7].A[2] = 4
		p := &c[6].A
		p[0] = 3
		fmt.Println(c[6], c[7])
		full("grow struct", slices.Grow([]S(nil), 3)[:2])
	})
	try("deep", func() {
		var s []D
		s = append(s, D{}, D{}, D{})
		s = append(s, D{})
		c := s[:cap(s)]
		c[5].M[1][1] = "x"
		fmt.Printf("%q\n", c)
		var n [][2][3]int
		n = append(n, [2][3]int{{1}}, [2][3]int{}, [2][3]int{})
		n = append(n, [2][3]int{{1}})
		n = n[:cap(n)]
		n[5][1][2] = 6
		fmt.Println(n)
	})
	try("generic elem", func() {
		var s []G[[2]int]
		s = append(s, G[[2]int]{}, G[[2]int]{}, G[[2]int]{[2]int{1, 2}})
		s = append(s, G[[2]int]{})
		full("G", s)
	})
	try("empties", func() {
		var s [][2]int
		var none [][2]int
		s = append(s)
		s = append(s, none...)
		fmt.Println(s == nil, len(s), cap(s))
		s = append(s, [][2]int{}...)
		fmt.Println(s == nil)
		s = append([][2]int{}, none...)
		fmt.Println(s == nil, len(s), cap(s))
		s = append(make([][2]int, 0, 2), none...)
		full("empties", s)
		s = add(s)
		s = add(s, none...)
		full("empties2", s)
		s = grow(s, 0)
		full("empties3", s)
	})
	try("grow", func() {
		s := [][2]int{{1, 2}}
		s = grow(s, 2)
		full("grow", s)
		s[2][1] = 5
		s = grow(s, 5)
		full("grow2", s)
		e := grow([][2]int{}, 3)
		full("grow empty", e)
		m := grow(make([][2]int, 0, 1), 3)
		full("grow make", m)
		z := grow(s[:0], 3)
		full("grow reslice", z)
	})
	try("stale", func() {
		s := [][2]int{{1, 2}, {3, 4}, {5, 6}, {7, 8}}
		p := &s[2]
		q := &s[3][1]
		t := grow(s[:1], 2)
		fmt.Println(s, t, *p, *q)
		t[2][0] = 40
		*q = 41
		fmt.Println(s, t, *p, *q)
	})
	try("slices", func() {
		s := [][2]int{{1, 2}, {3, 4}}
		full("Grow", slices.Grow(s, 5))
		full("Insert", slices.Insert(s, 1, [2]int{9, 9}, [2]int{8, 8}))
		full("Insert nil", slices.Insert([][2]int(nil), 0, [2]int{9, 9}))
		full("Concat", slices.Concat(s, s, s))
		full("Repeat", slices.Repeat(s, 2))
		full("Clone", slices.Clone(s))
		full("Clone3", slices.Clone([][2]int{{1}, {2}, {3}}))
		full("Replace", slices.Replace(slices.Clone(s), 0, 1, [2]int{7}, [2]int{6}, [2]int{5}))
		full("Delete", slices.Delete(slices.Clone(s), 0, 1))
		full("Collect", slices.Collect(slices.Values([][2]int{{1}, {2}, {3}})))
		full("Compact", slices.Compact([][2]int{{1}, {1}, {3}}))
		full("Sorted", slices.SortedFunc(slices.Values(s), func(a, b [2]int) int { return b[0] - a[0] }))
		full("Clip", append(slices.Clip(s), [2]int{3, 3}))
	})
	try("reflect", func() {
		s := [][2]int{{1, 2}, {3, 4}, {5, 6}}
		v := reflect.Append(reflect.ValueOf(s), reflect.ValueOf([2]int{7, 7}))
		full("rappend", v.Interface().([][2]int))
		w := reflect.ValueOf(&s).Elem()
		w.Grow(4)
		full("rgrow", s)
		w.SetLen(w.Cap())
		fmt.Println(s, w.Index(w.Len()-1).Len())
		s = append(s, [2]int{1})
		full("rgrow append", s)
		m := reflect.MakeSlice(reflect.TypeOf(s), 1, 2)
		m = reflect.Append(m, reflect.ValueOf([2]int{1, 1}), reflect.ValueOf([2]int{2, 2}))
		full("rmake", m.Interface().([][2]int))
		x := reflect.AppendSlice(reflect.ValueOf([][2]int(nil)), reflect.ValueOf(s[:3]))
		full("rslice", x.Interface().([][2]int))
	})
	try("defined", func() {
		var l L
		l = append(l, [2]int{1, 1})
		l = append(l, [2]int{2, 2}, [2]int{3, 3})
		full("L", l)
		l = L(grow(l, 1))
		full("L2", l)
	})
	try("other elems", func() {
		full("ptr", append([]*[2]int{nil, nil, nil}, nil))
		full("iface", append([]any{1, 2, 3}, [2]int{}))
		full("nested", append([][][2]int{nil, {{1, 1}}, nil}, nil))
		full("zero", append([][0]int{{}, {}, {}}, [0]int{}))
		full("str", append([]string{"a", "b", "c"}, "d"))
		full("fn", append([]func(){nil, nil, nil}, nil))
		full("bytes", append([][5]byte{{}, {}, {}}, [5]byte{1}))
	})
	try("mixed", func() {
		m := map[string][][2]int{}
		for i := range 7 {
			m["k"] = append(m["k"], [2]int{i, i})
		}
		full("map", m["k"])
		st := struct{ F [][2]int }{}
		for i := range 3 {
			st.F = append(st.F, [2]int{i})
		}
		full("field", st.F)
		keep = st.F
		sort.Slice(st.F, func(i, j int) bool { return st.F[i][0] > st.F[j][0] })
		full("sorted", st.F)
		a := append(st.F, [2]int{70})
		b := append(st.F, [2]int{80})
		fmt.Println(a, b)
		copy(st.F[:cap(st.F)], [][2]int{{6}, {6}, {6}, {6}})
		fmt.Println(a, b)
		clear(st.F[:cap(st.F)])
		fmt.Println(a, st.F[:cap(st.F)])
	})
	try("full slice", func() {
		s := [][2]int{{1}, {2}, {3}, {4}}
		t := append(s[:1:2], [2]int{9})
		u := append(t, [2]int{8})
		full("t", t)
		full("u", u)
		fmt.Println(s)
		var back [4][2]int
		b := append(back[:1], [2]int{3, 3})
		fmt.Println(back, b)
		b = append(b, back[:]...)
		full("b", b)
	})
}
