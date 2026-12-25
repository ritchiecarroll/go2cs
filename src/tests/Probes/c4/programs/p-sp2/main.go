package main

import (
	"fmt"
	"testing"
	"unsafe"
)

type G[T any] struct{ V T }
type H[T any] struct {
	A G[T]
	B [2]T
	N int
}
type In interface{ Do() int }
type E struct {
	In
	A [2]int
}
type Emb struct {
	*E
	F [1]func() int
	M map[string]int
}
type Rec struct {
	Kids []Rec
	Id   [2]byte
}

func try(n string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", r)
		}
	}()
	f()
}

func fill[T any](vs ...T) []T {
	var s []T
	for _, v := range vs {
		s = append(s, v)
	}
	return s
}

// the first elements are zeros made where only T is known
func zeros[T any](v T) []T {
	var z T
	s := []T{}
	s = append(s, z, z, z)
	s = append(s, z)
	s = append(s, v)
	s = append(s, v)
	return s
}

func wrapZero[T any](v T) []G[T] {
	var s []G[T]
	s = append(s, G[T]{}, G[T]{}, G[T]{})
	s = append(s, G[T]{})
	s = append(s, G[T]{v})
	s = append(s, G[T]{v})
	return s
}

func deepZero[T any](v T) []H[T] {
	var s []H[T]
	for range 5 {
		s = append(s, H[T]{N: 1})
	}
	s = append(s, H[T]{A: G[T]{v}, B: [2]T{v, v}, N: 2})
	s = append(s, H[T]{A: G[T]{v}, B: [2]T{v, v}, N: 3})
	return s
}

func missing[K comparable, T any](m map[K]T, k K, v T) []T {
	s := []T{m[k], m[k], m[k]}
	s = append(s, m[k])
	s = append(s, v)
	s = append(s, v)
	return s
}

func closed[T any](v T) []T {
	c := make(chan T)
	close(c)
	s := append([]T(nil), <-c, <-c, <-c)
	s = append(s, <-c)
	s = append(s, v, v)
	return s
}

func main() {
	try("fill", func() { fmt.Println(fill([2]int{1, 2}, [2]int{3, 4}, [2]int{5, 6}, [2]int{7, 8}, [2]int{9, 10})) })
	try("zeros", func() { s := zeros([2]int{1, 2}); fmt.Println(s[4:], len(s[5]), s[5] == [2]int{1, 2}) })
	try("zeros2", func() { s := zeros([2][2]string{{"a", "b"}}); fmt.Printf("%q\n", s[4:]) })
	try("wrap", func() { s := wrapZero([2]int{1, 2}); fmt.Println(s[4:], len(s[5].V)); s[5].V[1] = 7; fmt.Println(s[4:]) })
	try("deep", func() { s := deepZero([2]int{1, 2}); fmt.Println(s[5:]); s[6].B[1][1] = 7; fmt.Println(s[5:]) })
	try("missing", func() { s := missing(map[int][2]int{}, 1, [2]int{1, 2}); fmt.Println(s[4:]) })
	try("closed", func() { s := closed([2]int{1, 2}); fmt.Println(s[4:]) })
	try("concrete wrap", func() {
		var s []G[[2]int]
		for i := range 7 {
			s = append(s, G[[2]int]{V: [2]int{i, i}})
		}
		fmt.Println(s, s[6].V[1])
		t := []G[[2]int]{{}, {}, {}}
		t = append(t, G[[2]int]{})
		t = append(t, G[[2]int]{V: [2]int{5, 5}})
		t = append(t, G[[2]int]{V: [2]int{6, 6}})
		fmt.Println(t[4:])
	})
	try("embed", func() {
		var s []E
		for i := range 5 {
			s = append(s, E{A: [2]int{i}})
		}
		c := s[:cap(s)]
		fmt.Println(c[7].In == nil, c[7].A, c[4].A)
		var e []Emb
		for range 3 {
			e = append(e, Emb{E: &E{}})
		}
		d := e[:cap(e)]
		fmt.Println(d[3].E == nil, d[3].F[0] == nil, d[3].M == nil, len(d))
		e = append(e, Emb{E: &E{A: [2]int{4, 4}}})
		fmt.Println(d[3].E.A, d[3].A[1])
	})
	try("rec", func() {
		var s []Rec
		for i := range 5 {
			s = append(s, Rec{Id: [2]byte{byte(i)}})
			s[i].Kids = append(s[i].Kids, Rec{Id: [2]byte{9}})
		}
		c := s[:cap(s)]
		fmt.Println(c)
	})
	try("pointers", func() {
		s := append([][2]int{{1}, {2}, {3}}, [2]int{4})
		c := s[:cap(s)]
		p := &c[4]
		q := &c[4][1]
		s = append(s, [2]int{5, 6})
		fmt.Println(*p, *q)
		*q = 60
		p[0] = 50
		fmt.Println(s, c)
		r := c[4:5]
		clear(r)
		fmt.Println(*p, *q, s)
	})
	try("unsafe", func() {
		s := append([][2]int32{{1}, {2}, {3}}, [2]int32{4, 5})
		f := unsafe.Slice((*int32)(unsafe.Pointer(&s[0])), len(s)*2)
		fmt.Println(f)
	})
	try("arrays of slices", func() {
		var s [][2][]int
		s = append(s, [2][]int{{1}}, [2][]int{}, [2][]int{})
		s = append(s, [2][]int{nil, {2}})
		c := s[:cap(s)]
		c[5][1] = append(c[5][1], 4)
		fmt.Println(c, c[4][0] == nil)
	})
	try("queue", func() {
		var q [][2]int
		sum := 0
		q = append(q, [2]int{0, 0})
		for len(q) > 0 && sum < 5000 {
			x := q[0]
			q = q[1:]
			sum += x[0]
			q = append(q, [2]int{x[0] + 1, x[1]}, [2]int{x[0], x[1] + 1})
		}
		fmt.Println(sum, len(q), q[len(q)-1])
	})
	try("stack", func() {
		st := [][2]int{{0, 0}}
		n := 0
		for len(st) > 0 {
			t := st[len(st)-1]
			st = st[:len(st)-1]
			n++
			if t[0] < 6 {
				st = append(st, [2]int{t[0] + 1, t[1]})
				st = append(st, [2]int{t[0] + 1, t[1] + 1})
			}
		}
		fmt.Println(n, cap(st))
	})
	try("allocs", func() {
		s := make([]int, 0, 1)
		fmt.Println(testing.AllocsPerRun(10, func() { s = append(s[:0:0], 1, 2, 3) }))
	})
}
