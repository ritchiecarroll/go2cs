package main

import "fmt"

// A nil pointer in an interface is not the nil interface: i == p is false for a nil i and a nil p, and true where i holds
// a nil pointer of that type.

type shape interface{ area() int }
type sq struct{ n int }

func (s *sq) area() int { return 0 }

type tri struct{ n int }

func (t tri) area() int { return t.n }

var noSquare *sq

func noResult() *sq { return nil }

func nilPointers() {
	var i shape
	var e any
	var p *sq
	var a *tri
	var f *shape
	m := map[string]shape{}
	fmt.Println("local", i == p, p == i, i != p)
	fmt.Println("package", i == noSquare, noSquare == i)
	fmt.Println("call", i == noResult(), noResult() != i)
	fmt.Println("any", e == p, e == noSquare, e == a, e == f)
	fmt.Println("map element", m["x"] == p, m["x"] == noSquare)
	fmt.Println("nil word", i == nil, p == nil)
	fmt.Println("conversion", i == shape(p), i == (*sq)(nil), e == (*sq)(nil), e == any(p))
	i = p
	fmt.Println("holds nil", i == p, i == noSquare, i == nil, i != noResult())
	e = p
	fmt.Println("any holds nil", e == p, e == a, e == nil, e == i)
	var ch chan int
	var u any
	fmt.Println("chan", u == ch)
	switch i {
	case nil:
		fmt.Println("switch nil")
	case noSquare:
		fmt.Println("switch pointer")
	}
	var z shape
	switch z {
	case noSquare:
		fmt.Println("switch pointer")
	case nil:
		fmt.Println("switch nil")
	}
	type pair struct {
		s shape
		q *sq
	}
	var pr pair
	fmt.Println("fields", pr.s == pr.q, pr.q != pr.s)
	arr := []shape{nil, p}
	for k, v := range arr {
		fmt.Println("range", k, v == p, v == noSquare)
	}
}
