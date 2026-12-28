package main

import (
	"fmt"

	"go2cs/ParameterizedInterfaceAdapters/lib"
)

type I[T I[T]] interface{ Same(T) bool }

type S struct{ n int }

func (s *S) Same(o *S) bool {
	if o == nil {
		return s == nil
	}
	return s == o
}

type picker struct{}

func (picker) Take(s *S) string {
	if s == nil {
		return "nil"
	}
	return fmt.Sprint(s.n)
}
func (picker) Many(s ...*S) int       { return len(s) }
func (picker) Two(n int, s *S) string { return fmt.Sprint(n, s == nil) }

type slices struct{}

func (slices) Take(s []int) string       { return fmt.Sprint(s == nil, len(s)) }
func (slices) Many(s ...[]int) int       { return len(s) }
func (slices) Two(n int, s []int) string { return fmt.Sprint(n, s == nil) }

type funcs struct{}

func (funcs) Take(f func()) string       { return fmt.Sprint(f == nil) }
func (funcs) Many(s ...func()) int       { return len(s) }
func (funcs) Two(n int, s func()) string { return fmt.Sprint(n, s == nil) }

type anys struct{}

func (anys) Take(f any) string       { return fmt.Sprint(f == nil) }
func (anys) Many(s ...any) int       { return len(s) }
func (anys) Two(n int, s any) string { return fmt.Sprint(n, s == nil) }

type slot[T any] struct{ v T }

func (h slot[T]) Set(v T) slot[T] { h.v = v; return h }

type W[T W[T]] interface{ Alike(T) bool }

func (s *S) Alike(o *S) bool { return s.Same(o) }

type set[T W[T]] struct{ items []T }

func (g *set[T]) Put(v T) int { g.items = append(g.items, v); return len(g.items) }
func (g set[T]) Has(v T) bool { return len(g.items) > 0 && g.items[0].Alike(v) }

type both interface{ I[*S] }

type wrapped struct{ I[*S] }

func same[T I[T]](x T) bool { return x.Same(x) }

func nilArguments() {
	s := &S{1}
	var w I[*S] = s
	fmt.Println(w.Same(nil), w.Same(s), w.Same((*S)(nil)), same(s))
	var j lib.J[*S] = s
	fmt.Println(j.Same(nil), j.Same(s))
	fmt.Println(lib.Ask(s, nil))
	f := w.Same
	fmt.Println(f(nil), f(s))
	g := I[*S].Same
	fmt.Println(g(w, nil), g(w, s))
	defer func() { fmt.Println("deferred", w.Same(nil)) }()
	defer w.Same(nil)

	set1 := &set[*S]{}
	fmt.Println(set1.Put(s), set1.Put(nil), set1.Has(s), set1.Has(nil))
	var a1 W[*S] = s
	fmt.Println(a1.Alike(nil), a1.Alike(s))
	var b both = s
	fmt.Println(b.Same(nil), wrapped{s}.Same(nil), wrapped{s}.Same(s))

	var p lib.Pick[*S] = picker{}
	fmt.Println(p.Take(nil), p.Many(nil, s), p.Two(1, nil))
	var q lib.Pick[[]int] = slices{}
	fmt.Println(q.Take(nil), q.Many(nil, nil), q.Two(1, nil))
	var r lib.Pick[func()] = funcs{}
	fmt.Println(r.Take(nil), r.Many(nil, nil), r.Two(1, nil))
	var a lib.Pick[any] = anys{}
	fmt.Println(a.Take(nil), a.Many(nil, nil), a.Two(1, nil))
	fmt.Println(slot[*S]{}.Set(nil).v == nil, slot[map[string]int]{}.Set(nil).v == nil)
}
