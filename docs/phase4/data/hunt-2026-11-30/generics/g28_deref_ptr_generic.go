package main

import "fmt"

func Deref[T any](p *T, def T) T {
	if p == nil {
		return def
	}
	return *p
}

func Ptr[T any](v T) *T { return &v }

func Swap[T any](a, b *T) { *a, *b = *b, *a }

type S struct {
	N int
	L []int
}

func main() {
	x := 5
	p := Ptr(x)
	*p = 6
	fmt.Println(x, *p, Deref[int](nil, 9), Deref(p, 0))
	s := S{1, []int{1}}
	ps := Ptr(s)
	ps.N = 2
	ps.L[0] = 7
	fmt.Println(s, *ps)
	a, b := "a", "b"
	Swap(&a, &b)
	fmt.Println(a, b)
	arr := [2]int{1, 2}
	pa := Ptr(arr)
	pa[0] = 9
	fmt.Println(arr, *pa)
	n := new(S)
	m := Deref(n, S{})
	m.N = 3
	fmt.Println(n.N, m.N)
}
