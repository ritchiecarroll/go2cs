package main

import (
	"fmt"
	"reflect"
	"slices"
	"sort"
	"sync"
)

var out []string

func tr(s string, v int) int { out = append(out, s); return v }
func flush(n string)         { fmt.Println(n, out); out = nil }

func mk[S ~[]E, E any](n, c int) S { return make(S, n, c) }

func g() (int, int)      { return tr("g", 1), 2 }
func g2() (int, int)     { return tr("g2", 1), 2 }
func f(a, b int) int     { return tr("f", a+b) }
func h() int             { return tr("h", 1) }
func k(a, b int) int     { return tr("k", a+b) }

type H struct{ f func(int) string }

func (h *H) reset() int { h.f = func(int) string { return "new" }; return 1 }

func set[T any](p *T, v T) { *p = v }

type holder struct {
	a [3]int
	n int
}

type st struct{ A int }

func id[T any](v T) T { return v }
func p1() uintptr { v := struct{ A int }{1}; f := id[struct{ A int }]; _ = v; return reflect.ValueOf(f).Pointer() }
func apply[T any](f func(T) T, v T) uintptr { return reflect.ValueOf(f).Pointer() }
func p2() uintptr { v := struct{ B int }{1}; return apply(id, v) }
func p3() uintptr { v := struct{ B int }{1}; return apply(id, v) }

type T struct {
	a int
	_ [2]int
}

type conn struct{ n int }
type session struct{ *conn }
type handler struct{ session }

func try(n string, f func()) {
	defer func() { if r := recover(); r != nil { fmt.Println(n, "PANIC", r) } }()
	f()
}

type S2 struct{ v []struct{ A any } }

func ins(tag string) any {
	return []struct{ A interface{} }{{1}}
}

func fx() (int, int) { return 7, 8 }

func one1() any { type C = int32; return struct{ C }{} }

func main() {
	try("mk", func() { fmt.Println("mk cap", cap(mk[[]int](5, -1))) })
	fmt.Println(k(h(), f(g())), f(g2()))
	flush("spread")
	hh := &H{f: func(int) string { return "old" }}
	fmt.Println("funcvar", hh.f(hh.reset()))
	a := [2]int{1, 2}
	s := a[:]
	set(&a, [2]int{8, 9})
	fmt.Println("set", a, s)
	rows := [][2]int{0: {3, 1}, 1: {1, 2}}
	first := rows[0][:]
	slices.SortFunc(rows, func(a, b [2]int) int { return a[0] - b[0] })
	fmt.Println("sortfunc", rows, first)
	rows = [][2]int{0: {3, 1}, 1: {1, 2}}
	first = rows[0][:]
	sort.Slice(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })
	fmt.Println("sort.Slice", rows, first)
	var x3, d [3]int
	d = [3]int{7, 8, 9}
	x3, x3[0] = d, 10
	fmt.Println("whole", x3)
	hv := holder{n: 1}
	hv, hv.n = holder{}, 10
	fmt.Println("whole struct", hv.n)
	x := []int{1, 2, 3}
	try("t1", func() { x[1], x[3] = 4, 5 })
	fmt.Println("t1", x)
	n := 1
	try("t2", func() { n, v := 2, x[len(x)+1]; _, _ = n, v })
	func() {
		defer func() { recover() }()
		var v int
		n, v = 2, x[9-len(x)]
		_ = v
	}()
	fmt.Println("t2 n", n)
	v := 0
	try("t3", func() { v, x[3] = fx() })
	fmt.Println("t3 v", v)
	bumped := false
	bump := func() int { bumped = true; return 1 }
	kk := 9
	try("t4", func() { x[kk] = bump() })
	fmt.Println("t4 bumped", bumped)
	zero := 0
	try("t5", func() { x[kk] = 7 / zero })
	fmt.Println("anon same func ptr p2/p3", p2() == p3(), p1() == p1())
	var t T
	fmt.Println("blank", t, T{}, new(T))
	hd := handler{}
	try("nilembed", func() { p := &hd.n; fmt.Println("nilembed no panic", p == nil) })
	_, ok := ins("x").([]struct{ A any })
	fmt.Println("two spellings", ok)
	var a1, a2 any
	{
		type C = int32
		a1 = struct{ C }{}
	}
	{
		type C = uint32
		a2 = struct{ C }{}
	}
	fmt.Println("local alias", a1 == a2)
	fmt.Printf("%+v\n%+v\n%+v\n%+v\n%+v\n%+v\n", sync.Mutex{}, sync.RWMutex{}, sync.Once{}, sync.WaitGroup{}, sync.Pool{}, sync.Map{})
	var wg sync.WaitGroup
	wg.Add(1)
	b := wg
	b.Done()
	fmt.Println("copied")
	type loc struct{ n int }
	fmt.Printf("%T\n", G[loc]{})
}

type G[T any] struct{ v T }
