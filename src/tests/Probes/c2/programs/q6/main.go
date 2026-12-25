package main

import (
	"fmt"

	"example/q6/in"
)

type W struct {
	in.C
	a in.A
}

func f(a in.A) in.B { return in.B{Y: a.X + 1} }

func main() {
	a := in.A{X: 3, S: []string{"s"}}
	w := W{in.Of(f(a)), in.Mk()}
	var p *in.A = &a
	p.X++
	h, k := mk()
	fmt.Println(h.any, h.f(1), h.m, h.k, h.e.N, h.i.Kind(), k)
	ch := make(chan in.A, 1)
	ch <- a
	i, n := use(ch, &in.B{Y: 1}, func(in.A) in.I { return in.E{} })
	fmt.Println(i.Kind(), n)
	fmt.Println(a, w, []in.A{a}, map[string]in.B{"k": {Y: 2}}, a.X == 4)
}
