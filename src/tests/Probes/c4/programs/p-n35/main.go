package main

import "fmt"

type in struct{ x int }
type hdr struct {
	n  int
	in in
	a  [3]int
}

func try(n string, f func()) {
	defer func() { fmt.Println(n, recover()) }()
	f()
	fmt.Print("no panic ")
}

func main() {
	var h *hdr
	var pa *[3]int
	var p *in
	var q *int
	try("field", func() { p = &h.in })
	fmt.Println(p == nil)
	try("int field", func() { q = &h.n })
	fmt.Println(q == nil)
	try("elem", func() { q = &pa[1] })
	try("array field elem", func() { q = &h.a[1] })
	try("nested", func() { q = &h.in.x })
	try("deref", func() { q = &(*h).n })
	try("slice", func() { _ = h.a[:] })
	try("passed", func() { use(&h.in) })
}

//go:noinline
func use(p *in) { fmt.Print("used ") }
