package main

import "fmt"

// A pointer receiver stored whole as a value (an interface element, a map key or value, a var declaration, an any
// slot) is the pointer itself, so a write through the stored value reaches the receiver.

type rctr struct{ n int }

func (r *rctr) Inc() { r.n++ }

func (r *rctr) elems() int {
	g := []incr{1: r}
	g[1].Inc()
	h := [][]incr{{r}}
	h[0][0].Inc()
	m := map[string]incr{"k": r}
	m["k"].Inc()
	a := [1]incr{r}
	a[0].Inc()
	return r.n
}

func (r *rctr) decls() int {
	var x incr = r
	x.Inc()
	var y = r
	y.n++
	var z *rctr = r
	z.n++
	var w any = r
	w.(*rctr).n++
	return r.n
}

func (r *rctr) holders() int {
	s := []any{r}
	s[0].(*rctr).n++
	m := map[string]*rctr{"k": r}
	m["k"].n++
	k := map[*rctr]int{r: 1}
	for p := range k {
		p.n++
	}
	t := struct{ v any }{r}
	t.v.(*rctr).n++
	return r.n
}

func foldRecv() {
	r := &rctr{}
	e := r.elems()
	d := r.decls()
	h := r.holders()
	fmt.Println("receiver held", e, d, h, r.n)
}
