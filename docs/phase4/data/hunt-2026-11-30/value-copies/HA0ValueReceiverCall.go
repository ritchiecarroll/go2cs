package main

import "fmt"

type S struct{ A [2]int }

func (s S) Mut() S {
	s.A[0] = 9
	return s
}

type N [2]int

func (n N) Mut() N {
	n[1] = 8
	return n
}

func main() {
	s := S{[2]int{1, 2}}
	r := s.Mut()
	fmt.Println(s, r)
	p := &s
	q := p.Mut()
	fmt.Println(s, q)
	n := N{1, 2}
	m := n.Mut()
	fmt.Println(n, m)
	f := S.Mut
	g := f(s)
	fmt.Println(s, g)
}
