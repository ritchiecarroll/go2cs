package main

import (
	"fmt"

	"P3N2D/lib"
)

type h1 struct{ *lib.PtrIn }

type h2 struct{ lib.PtrIn }

type h3 struct{ *lib.Chain }

type h4 struct{ *lib.Board }

type h5 struct{ *lib.Wide }

func f1(h h1) {
	defer h.Inc()
	defer h.Add(2)
}

func f2(h h2) {
	defer h.Inc()
	defer h.Add(3)
}

func f3(h h3) {
	defer h.Plus(4)
}

func f4(h h4) {
	defer h.Inc()
	defer h.Add(5)
}

func f5(h h5) {
	defer h.Plus(6)
}

func g1(h h1, ch chan int) { go h.Send(ch) }

func main() {
	a := h1{lib.NewPtrIn()}
	f1(a)
	b := h2{*lib.NewPtrIn()}
	f2(b)
	c := h3{lib.NewChain()}
	f3(c)
	d := h4{lib.NewBoard()}
	f4(d)
	e := h5{lib.NewWide()}
	f5(e)
	fmt.Println(a.N(), b.N(), c.Total(), d.N(), e.Total())
	ch := make(chan int)
	g1(a, ch)
	fmt.Println(<-ch)
}
