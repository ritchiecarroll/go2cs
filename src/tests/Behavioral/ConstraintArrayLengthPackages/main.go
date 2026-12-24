// Generic code over a constraint that names one array length, across packages: a foreign generic struct and generic
// functions of an importable package, embedded and nested structs, globals, assertions and type switches.
package main

import (
	"ConstraintArrayLengthPackages/lib"
	"fmt"
	"sync"
)

type pair[T ~[2]int | ~[]int] struct {
	n    int
	a, b T
}

type holder struct {
	name string
	p    pair[[2]int]
	pair[[2]int]
}

type deep[T ~[2][3][2]int] struct{ v T }

type guarded[K lib.Key] struct {
	mu   sync.Mutex
	last K
	next *guarded[K]
}

type ptrs[K lib.Key] struct {
	p *K
	f func(K) K
}

type meth interface {
	~[2]int
	sum() int
}

type two [2]int

func (t two) sum() int { return t[0] + t[1] }

type withMethod[T meth] struct{ v T }

var global pair[[2]int]
var list = make([]pair[[2]int], 1)

func (g *guarded[K]) put(k K) K {
	g.mu.Lock()
	defer g.mu.Unlock()
	old := g.last
	g.last = k
	g.next = &guarded[K]{}
	return old
}

func (g *guarded[K]) assert(x any) (K, bool) {
	k, ok := x.(K)
	return k, ok
}

func (g *guarded[K]) local() any {
	type inner struct {
		k K
		n int
	}
	var i inner
	i.k[3] = 1
	return i.k
}

func (g *guarded[K]) generics() (K, int) {
	z, ok := lib.Last([]K(nil))
	_ = ok
	return z, len(lib.Zero[K]())
}

type three [3]int

type kinds[T ~[]int | ~[3]int] struct{}

func (kinds[T]) of(x any) string {
	switch v := x.(type) {
	case T:
		return fmt.Sprint("T", v)
	case nil:
		return fmt.Sprint("nil", *new(T))
	}
	v, ok := x.(T)
	return fmt.Sprint(ok, v)
}

func kind[T ~[]int | ~[3]int](x any) string {
	switch x.(type) {
	case T:
		return "T"
	}
	return "other"
}

func recvAll[K lib.Key](ks ...K) (out []K) {
	c := make(chan K, len(ks))
	for _, k := range ks {
		c <- k
	}
	close(c)
	for range len(ks) + 1 {
		out = append(out, <-c)
	}
	return out
}

func grow[K lib.Key](n int) []K {
	var s []K
	s = append(s, make([]K, n)...)
	var k K
	return append(s, k)
}

func main() {
	global.a[1] = 1
	list[0].b[0] = 2
	list = append(list, pair[[2]int]{n: 3})
	fmt.Println(global, list, len(list[1].a))
	h := holder{name: "h"}
	h.p.a[0], h.b[1] = 4, 5
	fmt.Println(h)
	arr := [2]pair[[2]int]{}
	arr[1].a[1] = 6
	fmt.Println(arr, [3]pair[[]int]{}[0].a == nil)
	var d deep[[2][3][2]int]
	d.v[1][2][1] = 7
	fmt.Println(d)

	g := &guarded[[4]byte]{}
	fmt.Println(g.put([4]byte{1}), g.last, g.next.last, g.next.next == nil)
	fmt.Println(g.assert("no"))
	fmt.Println(g.assert([4]byte{5}))
	fmt.Println(g.assert([5]byte{5}))
	fmt.Println(kind[[]int]([]int{1}), kind[[3]int]([3]int{}), kind[[3]int]([4]int{}), kind[three](three{}), kind[three]([3]int{}))
	fmt.Println(kinds[[]int]{}.of([]int{1}), kinds[[3]int]{}.of([3]int{}), kinds[[3]int]{}.of([4]int{}), kinds[three]{}.of(three{}))
	fmt.Println(g.local())
	fmt.Println(g.generics())
	fmt.Println(recvAll([4]byte{1}, [4]byte{2}), grow[[4]byte](1))
	var q ptrs[[4]byte]
	fmt.Println(q.p == nil, q.f == nil)

	var b lib.Box[[4]byte]
	b.Bump()
	fmt.Println(b.Bump())
	c := lib.Box[[4]byte]{}
	fmt.Println(c.Bump())
	e := lib.Box[[4]byte]{Open: [4]byte{9}}
	fmt.Println(e.Bump())
	fmt.Println(lib.Zero[[4]byte](), new(lib.Box[[4]byte]).Open)

	var w withMethod[two]
	w.v[1] = 8
	fmt.Println(w.v.sum(), w)
	x := global
	x.a[0] = 9
	fmt.Println(x == global, x.a, global.a)
	func() { global = pair[[2]int]{}; global.b[1]++ }()
	fmt.Println(global)
}
