package main

import (
	"container/list"
	"container/ring"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"unique"
)

type Conn interface{ Close() error }
type tcp struct{ id int }

func (c *tcp) Close() error { return nil }

type val struct{ id int }

func (v val) Close() error { return nil }

func eq[T comparable](a, b T) bool         { return a == b }
func idx[T comparable](s []T, v T) int     { for i, x := range s { if x == v { return i } }; return -1 }
func count[T comparable](s []T) map[T]int  { m := map[T]int{}; for _, x := range s { m[x]++ }; return m }

type Set[T comparable] struct{ m map[T]bool }

func (s *Set[T]) Add(v T) bool {
	if s.m == nil {
		s.m = map[T]bool{}
	}
	h := s.m[v]
	s.m[v] = true
	return !h
}

type Pair[A, B comparable] struct {
	A A
	B B
}
type hub struct {
	conns map[Conn]string
	any   map[any]string
	st    map[struct{ c Conn }]int
	ar    map[[1]Conn]int
}

func try(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", r)
		}
	}()
	fmt.Println(n, f())
}

type ck struct{ s string }

func main() {
	c, d := &tcp{1}, &tcp{1}
	var i, j Conn = c, c
	var k Conn = d
	var v, w Conn = val{1}, val{1}
	var ai, aj, ac any = i, j, c
	fmt.Println(eq(i, j), eq(i, k), eq(v, w), eq[Conn](c, i), eq[any](c, i), eq(ai, aj), eq(ai, ac), eq(ac, ai), eq[any](v, val{1}), eq[any](1, int8(1)))
	fmt.Println(i == Conn(c), i == c, ai == ac, ac == ai, any(i) == any(c), any(c) == any(i), i != k, v == w)
	cs := []Conn{d, c, v}
	fmt.Println(idx(cs, i), idx(cs, Conn(val{1})), slices.Index(cs, i), slices.Index(cs, Conn(c)), slices.Contains(cs, k), slices.Contains([]any{c}, any(i)), slices.Contains([]any{i}, any(c)), slices.Equal(cs, []Conn{k, i, w}))
	fmt.Println(len(count([]Conn{c, i, j, k, v, w})), len(count([]any{c, i, ai, ac, v, val{1}, 1, int8(1)})))
	var s Set[Conn]
	fmt.Println(s.Add(c), s.Add(i), s.Add(k), s.Add(v), s.Add(val{1}))
	var sa Set[any]
	fmt.Println(sa.Add(c), sa.Add(i), sa.Add(j), sa.Add(1), sa.Add(1.0))
	h := hub{map[Conn]string{c: "c"}, map[any]string{c: "c"}, map[struct{ c Conn }]int{{c}: 1}, map[[1]Conn]int{{c}: 1}}
	fmt.Println(h.conns[i], h.conns[c], h.any[i], h.any[c], h.any[ai], h.st[struct{ c Conn }{i}], h.ar[[1]Conn{i}])
	delete(h.conns, i)
	delete(h.any, i)
	delete(h.st, struct{ c Conn }{j})
	fmt.Println(len(h.conns), len(h.any), len(h.st))
	h2 := map[any]int{i: 1}
	h2[c]++
	fmt.Println(len(h2), h2[c])
	fmt.Println(Pair[Conn, any]{c, i} == Pair[Conn, any]{i, c}, struct{ a any }{c} == struct{ a any }{i}, [2]any{c, 1} == [2]any{i, 1}, any(struct{ a any }{c}) == any(struct{ a any }{i}))
	fmt.Println(maps.Equal(map[string]any{"a": c}, map[string]any{"a": i}), maps.Equal(map[Conn]int{c: 1}, map[Conn]int{i: 1}), reflect.DeepEqual(cs, []Conn{d, c, v}), reflect.DeepEqual(any(c), any(i)))
	ctx := context.WithValue(context.WithValue(context.Background(), any(c), "conn"), ck{"a"}, "ck")
	fmt.Println(ctx.Value(i), ctx.Value(c), ctx.Value(ck{"a"}), ctx.Value(ck{"b"}))
	var av atomic.Value
	av.Store(c)
	fmt.Println(av.CompareAndSwap(i, d), av.Load() == any(k), av.Swap(c) == any(d))
	fmt.Println(unique.Make(Conn(c)) == unique.Make(i), unique.Make("a") == unique.Make("a"), unique.Make(any(1)) == unique.Make(any(int8(1))), unique.Make(any(c)) == unique.Make(any(i)), unique.Make(math.Copysign(0, -1)) == unique.Make(0.0))
	l := list.New()
	e := l.PushBack(c)
	l.PushBack(i)
	n := 0
	for x := l.Front(); x != nil; x = x.Next() {
		if x.Value == any(i) {
			n++
		}
	}
	fmt.Println(n, l.Remove(e) == any(i), l.Len())
	r := ring.New(3)
	for q := range 3 {
		r.Value = q
		r = r.Next()
	}
	r.Do(func(a any) { fmt.Print(a, " ") })
	fmt.Println(r.Len())
	try("eq uncmp", func() any { return eq[any]([]int{1}, []int{1}) })
	try("idx uncmp", func() any { return idx([]any{1, []int{}}, any([]int{})) })
	try("count uncmp", func() any { return count([]any{[]int{}}) })
	try("contains uncmp", func() any { return slices.Contains([]any{map[int]int{}}, any(map[int]int{})) })
	try("sync.Map CAS uncmp", func() any { var m sync.Map; m.Store(1, []int{}); return m.CompareAndSwap(1, []int{}, 2) })
	try("sync.Map int kinds", func() any {
		var m sync.Map
		m.Store(1, "int")
		m.Store(int8(1), "int8")
		m.Store("1", "s")
		m.Store(1.0, "f")
		m.Store(val{1}, "v")
		m.Store([1]any{1}, "arr")
		a, _ := m.Load(1)
		b, _ := m.Load(int8(1))
		c, _ := m.Load(val{1})
		d, _ := m.Load([1]any{1})
		e, ok := m.Load([1]any{int8(1)})
		m.Store(math.Copysign(0, -1), "nz")
		z, zok := m.Load(0.0)
		m.Clear()
		_, ok2 := m.Load(1)
		x, l := m.LoadOrStore(nil, "nil")
		y, l2 := m.LoadOrStore(nil, "nil2")
		return []any{a, b, c, d, e, ok, z, zok, ok2, x, l, y, l2}
	})
	errs := []error{io.EOF, errors.New("EOF"), &pe{1}, pe2{1}}
	fmt.Println(slices.Index(errs, io.EOF), slices.Index(errs, error(pe2{1})), slices.Index(errs, error(&pe{1})), slices.Index(errs, errs[2]), eq(errs[2], errs[2]))
	fs := []func() bool{func() bool { return eq(math.NaN(), math.NaN()) }, func() bool { return eq(float32(0), float32(math.Copysign(0, -1))) }, func() bool { return eq(complex(math.NaN(), 0), complex(0, 0)) }, func() bool { return eq[any](math.NaN(), math.NaN()) }, func() bool { return slices.Contains([]float64{math.NaN()}, math.NaN()) }}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	fmt.Println(len(count([]float64{math.NaN(), math.NaN(), 0, math.Copysign(0, -1)})), len(count([]any{math.NaN(), math.NaN()})))
	ch1, ch2 := make(chan int), make(chan int)
	fmt.Println(eq(ch1, ch1), eq(ch1, ch2), eq(&c, &c), eq(c, d), eq([2]string{"a"}, [2]string{"a"}), eq(struct{ a, b string }{"x", "y"}, struct{ a, b string }{"x", "z"}))
}

type pe struct{ n int }

func (p *pe) Error() string { return "pe" }

type pe2 struct{ n int }

func (p pe2) Error() string { return "pe2" }
