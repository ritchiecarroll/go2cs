package main

import "fmt"

type Pt struct{ X, Y int }

type h struct{ f Pt }

func (s *h) set(p Pt) { s.f = p }

type node struct{ v int }

type NodeP *node

func send(c chan Pt, p Pt) { c <- p }

func redecl() {
	var x Pt
	x, n := struct{ X, Y int }{1, 2}, 1
	fmt.Println(x, n)
}

func deferm() {
	s := &h{}
	v := struct{ X, Y int }{3, 4}
	func() { defer s.set(v) }()
	fmt.Println(s.f)
}

func gofn() {
	c := make(chan Pt)
	v := struct{ X, Y int }{5, 6}
	go send(c, v)
	fmt.Println(<-c)
}

func iface() {
	var v NodeP = &node{7}
	var i any = (*node)(v)
	fmt.Println(i.(*node).v)
}

func main() {
	redecl()
	deferm()
	gofn()
	iface()
}
