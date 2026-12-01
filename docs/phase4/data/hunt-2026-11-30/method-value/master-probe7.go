package main

import "fmt"

type node struct{ kind int }

func (n node) Val() int { return n.kind }

type pair struct{ a, b node }

func ret(s []node) func() int { return s[0].Val }

func main() {
	var k func() int
	keep := func(f func() int) { k = f }

	loc := pair{node{1}, node{2}}
	keep(loc.b.Val)
	loc.b.kind = 9
	fmt.Println(k())

	pl := &pair{node{1}, node{2}}
	keep(pl.b.Val)
	pl.b.kind = 9
	fmt.Println(k())

	s := []node{{1}}
	k = s[0].Val
	s[0].kind = 2
	fmt.Println(k())

	fs := []func() int{s[0].Val}
	s[0].kind = 3
	fmt.Println(fs[0]())

	r := ret(s)
	s[0].kind = 4
	fmt.Println(r())

	chf := make(chan func() int, 1)
	chf <- s[0].Val
	s[0].kind = 5
	fmt.Println((<-chf)())

	st := struct{ f func() int }{f: s[0].Val}
	s[0].kind = 6
	fmt.Println(st.f())
}
