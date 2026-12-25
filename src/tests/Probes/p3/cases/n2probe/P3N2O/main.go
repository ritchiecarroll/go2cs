package main

import (
	"fmt"

	"P3N2O/lib"
)

type h1 struct{ *lib.PtrIn }

type h2 struct{ lib.PtrIn }

type h4 struct{ *lib.Board }

func f1(h h1) {
	defer func() { h.Inc() }()
	defer func() { h.Add(2) }()
}

func f2(h *h2) {
	defer func() { h.Inc() }()
	defer func() { h.Add(3) }()
}

func f4(h h4) {
	defer func() { h.Inc() }()
	defer func() { h.Add(5) }()
}

func g1(h h1, ch chan int) { go func() { h.Send(ch) }() }

func main() {
	a := h1{lib.NewPtrIn()}
	f1(a)
	b := &h2{*lib.NewPtrIn()}
	f2(b)
	d := h4{lib.NewBoard()}
	f4(d)
	fmt.Println(a.N(), b.N(), d.N())
	ch := make(chan int)
	g1(a, ch)
	fmt.Println(<-ch)
}
