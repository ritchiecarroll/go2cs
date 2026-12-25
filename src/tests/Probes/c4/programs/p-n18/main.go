package main

import "fmt"

type hdr struct {
	a   [4]int
	in  inner
	p   *inner
	m   [2][3]string
	nam arr
	s   []int
}
type inner struct {
	b [5]byte
	q *[7]int
}
type arr [6]int
type gen[T any] struct{ g [3]T }
type emb struct{ *inner }

func calls() *hdr { fmt.Print("called "); return nil }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic", r)
		}
	}()
	f()
}

func main() {
	var h *hdr
	var pa *[9]int
	var ph **hdr
	var g *gen[string]
	var e emb
	var hs []*hdr = make([]*hdr, 1)
	try("len", func() { fmt.Println(len(h.a), cap(h.a), len((*h).a), len(h.in.b), len(h.m), len(h.m[0]), len(h.nam)) })
	try("range", func() {
		for i := range h.a {
			fmt.Print(i, " ")
		}
		fmt.Println()
	})
	try("nested", func() {
		n := 0
		for i := range h.in.b {
			n += i
		}
		for range h.nam {
			n++
		}
		for i := range h.m[1] {
			n += i
		}
		for i := range h.a {
			n += i
		}
		fmt.Println(n)
	})
	try("ptr", func() {
		fmt.Println(len(pa), cap(pa), len(*pa))
		for i := range pa {
			fmt.Print(i, " ")
		}
		for i := range *pa {
			fmt.Print(i, " ")
		}
		fmt.Println()
	})
	try("generic", func() { fmt.Println(len(g.g)) })
	try("ptr field", func() { fmt.Println(len(h.p.b)) })
	try("ptr field q", func() { fmt.Println(len(h.p.q), len(*h.p.q)) })
	try("double", func() { fmt.Println(len((*ph).a), len((**ph).a)) })
	try("embedded", func() { fmt.Println(len(e.b)) })
	try("elem", func() { fmt.Println(len(hs[0].a), len(hs[5].a)) })
	try("call", func() { fmt.Println(len(calls().a)) })
	try("range call", func() {
		for i := range calls().a {
			fmt.Print(i, " ")
		}
		fmt.Println()
	})
	try("range value", func() {
		for i, v := range h.a {
			fmt.Print(i, v, " ")
		}
		fmt.Println()
	})
	try("slice", func() { fmt.Println(len(h.s)) })
	try("elemread", func() { fmt.Println(len(h.a[1:2])) })
	const c = len(hdr{}.a)
	const c2 = len([3]int{})
	fmt.Println(c, c2)
	var arr2 [len(h.a)]int
	fmt.Println(len(arr2))
	x := &hdr{}
	x.a[2] = 5
	fmt.Println(len(x.a), x.a, len(x.in.b), len(x.a[1:3]))
	for i := range x.a {
		x.a[i]++
	}
	fmt.Println(x.a)
}
