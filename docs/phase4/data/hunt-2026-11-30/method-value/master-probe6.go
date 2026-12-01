package main

import "fmt"

type node struct{ kind int }

func (n node) Val() int { return n.kind }

func mk() node { fmt.Println("mk"); return node{1} }

func twice(f func() int) int { return f() + f() }
func never(f func() int) int { return 0 }

func main() {
	// call-result receiver: Go calls mk once per method value, at evaluation
	fmt.Println(twice(mk().Val))
	fmt.Println(never(mk().Val))
	g := mk().Val
	fmt.Println("after bind")
	fmt.Println(g() + g())

	// slice element receiver: Go copies s[0] at evaluation
	s := []node{{1}}
	h := s[0].Val
	s[0].kind = 7
	fmt.Println(h())
	var k func() int
	keep := func(f func() int) { k = f }
	keep(s[0].Val)
	s[0].kind = 9
	fmt.Println(k())

	// map element and channel receive receivers
	m := map[string]node{"k": {1}}
	keep(m["k"].Val)
	m["k"] = node{5}
	fmt.Println(k())
	ch := make(chan node, 2)
	ch <- node{1}
	ch <- node{2}
	fmt.Println(twice((<-ch).Val), len(ch))

	// type assertion receiver
	var x any = node{1}
	keep(x.(node).Val)
	x = node{4}
	fmt.Println(k())

	// array element receiver
	a := [2]node{{1}, {2}}
	keep(a[1].Val)
	a[1].kind = 8
	fmt.Println(k())
}
