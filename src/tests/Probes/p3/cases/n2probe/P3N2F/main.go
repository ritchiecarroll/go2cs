package main

import (
	"fmt"

	"P3N2F/lib"
)

type h1 struct{ *lib.PtrIn }

type h3 struct{ *lib.Chain }

type h4 struct{ *lib.Board }

func f1(h h1) {
	inc := h.Inc
	add := h.Add
	defer inc()
	defer add(2)
}

func f3(h h3) {
	plus := h.Plus
	defer plus(4)
}

func f4(h h4) {
	inc := h.Inc
	defer inc()
	defer func() { h.Add(5) }()
}

func main() {
	a := h1{lib.NewPtrIn()}
	f1(a)
	c := h3{lib.NewChain()}
	f3(c)
	d := h4{lib.NewBoard()}
	f4(d)
	fmt.Println(a.N(), c.Total(), d.N())
}
