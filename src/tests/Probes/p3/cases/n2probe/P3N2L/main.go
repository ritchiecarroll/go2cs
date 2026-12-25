package main

import (
	"fmt"

	"P3N2L/lib"
)

type h3 struct{ *lib.Chain }

type h3v struct{ lib.Chain }

type h5 struct{ *lib.Wide }

type h6 struct{ *lib.Far }

type bare = lib.Chain

func f3(h h3) {
	defer h.Plus(4)
	defer h.Bump()
	h.Swap()
}

func f3p(h *h3) {
	defer h.Plus(5)
	h.Swap()
}

func f3v(h h3v) {
	defer h.Plus(6)
	h.Swap()
}

func f3b(c *lib.Chain) {
	defer c.Plus(7)
	c.Swap()
}

func f5(h h5) {
	defer h.Plus(6)
	defer h.Bump()
}

func f6(h h6) {
	defer func() { h.Plus(8) }()
}

func g3(h h3, ch chan int) {
	go h.Send(ch)
}

func main() {
	a := h3{lib.NewChain()}
	olda := a.Tally
	f3(a)
	fmt.Println(olda.Total(), a.Total())
	b := &h3{lib.NewChain()}
	oldb := b.Chain.Tally
	f3p(b)
	fmt.Println(oldb.Total(), b.Total())
	c := h3v{*lib.NewChain()}
	oldc := c.Tally
	f3v(c)
	fmt.Println(oldc.Total(), c.Total())
	d := lib.NewChain()
	oldd := d.Tally
	f3b(d)
	fmt.Println(oldd.Total(), d.Total())
	e := h5{lib.NewWide()}
	f5(e)
	fmt.Println(e.Total())
	f := h6{lib.NewFar()}
	f6(f)
	fmt.Println(f.Total())
	ch := make(chan int)
	g3(a, ch)
	fmt.Println(<-ch)
}
