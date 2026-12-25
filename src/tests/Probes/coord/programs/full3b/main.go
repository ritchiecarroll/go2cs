package main

import "fmt"

type A [4]int

type AA A

type L []int

type LL L

type M map[string]L

type P *A

type H struct {
	a A
	l L
	p *A
}

type G[T any] []T

type GA[T any] [4]T

func gs[S ~[]E, E any](s S) (S, S) { a := s[1:3]; b := s[:2:2]; s[1] = s[0]; return a, b }

func ga[T any](g GA[T], v T) []T { s := g[1:2:3]; g[1] = v; return s }

func main() {
	a := A{1, 2, 3, 4}
	s := a[1:2:3]
	a[1] = 9
	fmt.Println(s, cap(s))
	pa := &a
	t := pa[1:2:3]
	pa[1] = 8
	fmt.Println(t, s)
	u := pa[1:]
	pa[2] = 7
	fmt.Println(u)
	aa := AA(a)
	v := aa[:2:2]
	aa[0] = 5
	fmt.Println(v, a[0])
	var p P = &a
	w := (*p)[1:2:2]
	p[1] = 6
	fmt.Println(w)
	h := H{a: a, l: L{1, 2, 3}, p: &a}
	x, y, z := h.a[1:2:2], h.l[1:2:2], h.p[1:2:2]
	h.a[1], h.l[1], h.p[1] = 11, 12, 13
	fmt.Println(x, y, z)
	m := M{"k": {1, 2, 3}}
	q := m["k"][0:1:1]
	m["k"][0] = 21
	fmt.Println(q)
	ll := LL{1, 2, 3}
	r := ll[1:3:3]
	ll[1] = 31
	fmt.Printf("%v %T\n", r, r)
	g := G[string]{"a", "b", "c"}
	gg := g[1:2:2]
	g[1] = "z"
	fmt.Printf("%v %T\n", gg, gg)
	b, c := gs(L{1, 2, 3})
	fmt.Println(b, c)
	fmt.Println(ga(GA[int]{1, 2, 3, 4}, 50))
	n := [][]L{{{1, 2, 3}}}
	o := n[0][0][1:2:2]
	n[0][0][1] = 41
	fmt.Println(o)
	for i, e := range []L{{1, 2, 3}, {4, 5, 6}} {
		f := e[i : i+1 : i+1]
		e[i] = 60 + i
		fmt.Println(f)
	}
	k := append(L(nil), a[:]...)
	d := append(k[:1:1], 99)
	fmt.Println(k, d)
}
