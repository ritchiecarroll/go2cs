package main

import (
	"fmt"

	"P3N2M/lib"
)

type h1 struct{ *lib.PtrIn }

type h2 struct{ lib.PtrIn }

type h4 struct{ *lib.Board }

func f1(h h1) {
	defer h.Inc()
	defer h.Add(2)
}

func f2(h h2) {
	defer h.Inc()
	defer h.Add(3)
}

func f4(h h4) {
	defer h.Inc()
	defer h.Add(5)
}

func f7(p *lib.PtrIn) {
	defer p.Inc()
}

func g1(h h1, ch chan int) { go h.Send(ch) }

func main() {
	a := h1{lib.NewPtrIn()}
	f1(a)
	b := h2{*lib.NewPtrIn()}
	f2(b)
	d := h4{lib.NewBoard()}
	f4(d)
	f7(a.PtrIn)
	fmt.Println(a.N(), b.N(), d.N())
	ch := make(chan int)
	g1(a, ch)
	fmt.Println(<-ch)
}
