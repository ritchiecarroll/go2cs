package main

import "fmt"

type P struct{ n int }

func (p *P) Get() int { return p.n }

type G interface{ Get() int }

func main() {
	p := &P{3}
	a := interface{}(p)
	q, ok := a.(*P)
	fmt.Println(ok, q == p)
	p.n = 9
	fmt.Println(a.(*P).n)
	var np *P
	b := interface{}(np)
	fmt.Println(b == nil, b.(*P) == nil)
}
