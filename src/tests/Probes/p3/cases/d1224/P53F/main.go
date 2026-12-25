// Parentheses around a pointer that is not a single name: a field, an element, a call's result, a dereference.
package main

import "fmt"

type node struct{ n int }

type holder struct {
	p   *node
	arr [2]*node
}

func get(p *node) *node { return p }

func fields(h *holder, s []*node, m map[string]*node, pp **node) string {
	a := (h.p)
	a.n++
	b := (s[0])
	b.n++
	c := (m["k"])
	c.n++
	d := (*pp)
	d.n++
	e := (get(h.p))
	e.n++
	f := (h.arr[1])
	f.n++
	g := (&h.arr)[0]
	g.n++
	var i any = (h.p)
	j := []*node{(h.p), (s[0])}
	j[1].n++
	k := (&node{n: 50})
	k.n++
	return fmt.Sprint(h.p.n, s[0].n, m["k"].n, (*pp).n, h.arr[1].n, h.arr[0].n, i == any(h.p), (h.p) == a, (s[0]) == b, (h.p) != nil, k.n,
		get((h.p)) == (h.p), (get(h.p)).n, (h.p).n, (*(h.p)).n)
}

func main() {
	h := &holder{p: &node{1}, arr: [2]*node{{10}, {20}}}
	s := []*node{{2}}
	m := map[string]*node{"k": {3}}
	p := &node{4}
	fmt.Println(fields(h, s, m, &p), h.p.n, s[0].n, m["k"].n, p.n)
}
