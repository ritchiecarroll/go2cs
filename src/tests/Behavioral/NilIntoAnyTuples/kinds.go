package main

import (
	"fmt"
	"iter"
	"maps"
	"unsafe"
)

func (t *T) String() string { return "T" }

// Every kind of result, each kind of range clause, and the interfaces that take an adapter.

type F func(int) int
type M map[string]*T
type S [2]int
type P *T

func genRange[K comparable, V any](m map[K]V) (ks, vs []string) {
	var k, v any
	for k, v = range m {
		ks = append(ks, fmt.Sprintf("%T %v", k, k == nil))
		vs = append(vs, fmt.Sprintf("%T %v", v, v == nil))
	}
	// Named, so the loop stays a lowered loop, which this program tests.
	values := maps.Values(m)
	for v = range values {
		vs = append(vs, fmt.Sprintf("%T %v", v, v == nil))
	}
	return
}

func seq() iter.Seq2[*T, F] {
	// Returned by name, so a loop over a call of it stays a lowered loop, which this program tests.
	walk := func(y func(*T, F) bool) { y(nil, nil) }
	return walk
}

func quad() (*T, F, unsafe.Pointer, M) { return nil, nil, nil, nil }
func dims() (*[3]int, [][2]int, P, S)  { return nil, nil, nil, S{1, 2} }

type G[X any] struct{ v any }

func (g *G[X]) set(f func() (X, error)) (err error) { g.v, err = f(); return }

func kinds() {
	var v, k any
	for _, v = range []F{nil} {
		fmt.Printf("%T %v\n", v, v == nil)
	}
	for _, v = range [2]S{{1, 2}, {3, 4}} {
		fmt.Printf("%T %v\n", v, v)
	}
	for k = range map[*T]int{nil: 1} {
		fmt.Printf("%T %v\n", k, k == nil)
	}
	ch := make(chan *T, 1)
	ch <- nil
	close(ch)
	for v = range ch {
		fmt.Printf("%T %v\n", v, v == nil)
	}
	for k, v = range seq() {
		fmt.Printf("%T %v %T %v\n", k, k == nil, v, v == nil)
	}
	for _, v = range []error{nil} {
		fmt.Printf("%T %v\n", v, v == nil)
	}
	for k, v = range "é" {
		fmt.Printf("%T %T\n", k, v)
	}
	for k = range 2 {
		fmt.Printf("%T\n", k)
	}
	var s fmt.Stringer
	for _, s = range []*T{nil} {
		fmt.Printf("%T %v\n", s, s == nil)
	}
	for _, s = range []V{{1}} {
		fmt.Printf("%T %v\n", s, s)
	}
	var er error
	for er, k = range map[E]int{{2}: 1} {
		fmt.Printf("%T %v %T\n", er, er, k)
	}
	fmt.Println(genRange(map[string]*T{"a": nil}))
	fmt.Println(genRange(map[S]S{{1}: {2}}))
	fmt.Println(genRange(map[int]error{1: nil}))
	var a [4]any
	a[0], a[1], a[2], a[3] = quad()
	fmt.Printf("%T %T %T %T\n", a[0], a[1], a[2], a[3])
	fmt.Println(a[0] == nil, a[1] == nil, a[2] == nil, a[3] == nil)
	a[0], a[1], a[2], a[3] = dims()
	fmt.Printf("%T %T %T %T\n", a[0], a[1], a[2], a[3])
	fmt.Println(a[0] == nil, a[1] == nil, a[2] == nil, a[3])
	k, v, _, a[0] = quad()
	fmt.Println(k == nil, v == nil, a[0] == nil)
	x, y, z, w := quad()
	fmt.Println(x == nil, y == nil, z == nil, w == nil)
	g := &G[*T]{}
	fmt.Println(g.set(func() (*T, error) { return nil, nil }), g.v == nil)
	h := &G[int]{}
	fmt.Println(h.set(func() (int, error) { return 7, nil }), h.v)
	e := &G[error]{}
	fmt.Println(e.set(func() (error, error) { return nil, nil }), e.v == nil)
	m := map[string]any{}
	i := 0
	m[fmt.Sprint(i)], i = func() (*T, int) { i = 5; return nil, 9 }()
	fmt.Println(len(m), m["0"] == nil, i)
}

type V struct{ n int }

func (v V) String() string { return fmt.Sprint("V", v.n) }

type E struct{ n int }

func (e E) Error() string { return fmt.Sprint("E", e.n) }
