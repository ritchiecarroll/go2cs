package main

import "fmt"

type node struct{ v int }
type NodePtr *node
type IntPtr *int
type Cmp interface{ comparable }
type Empty interface{}
type Both interface {
	any
	comparable
}
type A = any
type PtrC interface{ *int }
type ApxC interface{ ~*node }
type PT[T any] interface {
	*T
	comparable
}

func incCmp[T interface {
	*int
	comparable
}](p T) {
	*p += 1
}

func incSwap[T interface {
	any
	*int
}](p T) {
	*p += 2
}

func incThree[T interface {
	*int
	any
	comparable
}](p T) {
	*p += 3
}

func incEmpty[T interface {
	*int
	Empty
}](p T) {
	*p += 4
}

func incAlias[T interface {
	*int
	A
}](p T) {
	*p += 5
}

func incBoth[T interface {
	*int
	Both
}](p T) {
	*p += 6
}

func incNamed[T interface {
	PtrC
	any
}](p T) {
	*p += 7
}

func incNest[T interface {
	interface{ *int }
	comparable
}](p T) {
	*p += 8
}

func readUnion[T interface {
	*node | NodePtr
	comparable
}](p T) int {
	return (*node)(p).v
}

func readApx[T interface {
	ApxC
	Cmp
}](p T) int {
	return (*p).v
}

func setPair[T any, P PT[T]](p P, v T) { *p = v }

func same[T interface {
	*int
	comparable
}](a, b T) bool {
	return a == b
}

func sameApx[T interface {
	~*int
	comparable
}](a, b T) bool {
	return a == b
}

func isNil[T interface {
	*int
	any
}](p T) bool {
	return p == nil
}

func count[T interface {
	~*node
	comparable
}](ps ...T) int {
	m := map[T]int{}
	for _, p := range ps {
		m[p]++
	}
	return len(m)
}

func zero[T interface {
	*int
	any
}]() T {
	var z T
	return z
}

func mk[T interface {
	~*node
	any
}]() T {
	return T(&node{v: 9})
}

type holdAny[P interface {
	*node
	any
}] struct{ p P }

func (h holdAny[P]) read() int { return (*h.p).v }
func (h *holdAny[P]) set(p P)  { h.p = p }

type holdCmp[P interface {
	~*node
	comparable
}] struct {
	p P
	m map[P]string
}

func (h holdCmp[P]) read() int { return (*node)(h.p).v }

func main() {
	x := 0
	incCmp(&x)
	incSwap(&x)
	incThree(&x)
	incEmpty(&x)
	incAlias(&x)
	incBoth(&x)
	incNamed(&x)
	incNest(&x)
	fmt.Println(x)
	incCmp[*int](&x)
	f := incSwap[*int]
	f(&x)
	fmt.Println(x)
	n := &node{v: 3}
	var np NodePtr = &node{v: 4}
	fmt.Println(readUnion(n), readUnion(np), readApx(n), readApx(np))
	var s string
	setPair(&s, "hi")
	setPair[int, *int](&x, 1)
	fmt.Println(s, x)
	y := 1
	fmt.Println(same(&x, &x), same(&x, &y), sameApx(IntPtr(&x), IntPtr(&x)), sameApx(&x, &y))
	var nilp *int
	fmt.Println(isNil(nilp), isNil(&x), zero[*int]() == nil)
	fmt.Println(count(n, n, &node{}), count(np, np))
	fmt.Println(mk[*node]().v, (*node)(mk[NodePtr]()).v)
	h := holdAny[*node]{p: n}
	h.set(&node{v: 11})
	fmt.Println(h.read())
	hc := holdCmp[NodePtr]{p: np, m: map[NodePtr]string{np: "k"}}
	fmt.Println(hc.read(), hc.m[np])
}
