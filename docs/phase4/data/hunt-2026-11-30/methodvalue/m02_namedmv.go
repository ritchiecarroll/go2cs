package main

import "fmt"

type N int

func (n N) Get() N { return n }

type S string

func (s S) Get() S { return s }

type A [2]int

func (a A) Get() int { return a[0] }

type L []int

func (l L) Len() int { return len(l) }

type T struct{ n int }

func (t T) Get() int { return t.n }

func main() {
	n := N(1)
	fn := n.Get
	n = 2
	s := S("a")
	fs := s.Get
	s = "b"
	a := A{1, 2}
	fa := a.Get
	a[0] = 9
	l := L{1}
	fl := l.Len
	l = L{1, 2, 3}
	t := T{1}
	ft := t.Get
	t.n = 2
	fmt.Println(fn(), fs(), fa(), fl(), ft())
	var g func() N
	g = n.Get
	n = 3
	fmt.Println(g())
}
