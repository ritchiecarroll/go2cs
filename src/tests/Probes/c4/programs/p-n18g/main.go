package main

import "fmt"

type inner struct {
	b [5]byte
	q *[7]int
}
type arr [6]int
type hdr struct {
	a   [4]int
	in  inner
	p   *inner
	m   [2][3]string
	nam arr
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC")
		}
	}()
	f()
	fmt.Println(name, "ok")
}

func idx() int { fmt.Print("idx "); return 7 }

func main() {
	var h *hdr
	var ph **hdr
	var mp map[string]*hdr
	var hs []*hdr
	var an any
	one := 9
	try("range in.b", func() { for i := range h.in.b { _ = i } })
	try("range none", func() { for range h.nam { } })
	try("range m[1]", func() { for i := range h.m[1] { _ = i } })
	try("range m[v]", func() { for i := range h.m[one] { _ = i } })
	try("range i,_", func() { for i, _ := range h.a { _ = i } })
	try("range _,_", func() { for _, _ = range h.a { } })
	try("range p.b", func() { for i := range h.p.b { _ = i } })
	try("range p.q", func() { for i := range h.p.q { _ = i } })
	try("range *p.q", func() { for i := range *h.p.q { _ = i } })
	try("range **", func() { for i := range (**ph).a { _ = i } })
	try("range hs[5]", func() { for i := range hs[5].a { _ = i } })
	try("range idx", func() { for i := range hs[idx()].a { _ = i } })
	try("range assign", func() { var i int; for i = range h.a { }; _ = i })
	try("len m[v]", func() { _ = len(h.m[one]) })
	try("len map", func() { _ = len(mp["a"].a) })
	try("len assert", func() { _ = len(an.(*hdr).a) })
	try("len idx", func() { _ = len(hs[idx()].a) })
	try("len conv", func() { _ = len((*hdr)(h).a) })
	try("len lit", func() { _ = len([]*hdr{nil}[0].a) })
	try("len funclit", func() { _ = len([]func(){func() {}}) })
	try("len lencall", func() { _ = len(h.m[len(hs)]) })
	c := make(chan *hdr, 1); c <- nil
	try("len recv", func() { _ = len((<-c).a) })
	fmt.Println(len(c))
}
