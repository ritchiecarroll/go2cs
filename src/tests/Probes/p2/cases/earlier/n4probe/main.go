package main

import (
	"example.com/n4/lib"
)

type h1 struct{ *lib.PtrIn }

type h2 struct{ lib.PtrIn }

type h3 struct{ *lib.Chain }

type h4 struct{ *lib.Board }

func deferred(h h1) {
	defer h.Inc()
	h.Swap()
}

func value(h h1) {
	inc := h.Inc
	h.Swap()
	inc()
}

func spawned(h h1, done chan bool) {
	go func() { <-done }()
	_ = h
}

func deferredValueEmbed(h *h2) {
	defer h.Inc()
	h.Swap()
}

func deferredChain(h h3) {
	defer h.Plus()
	h.Swap()
}

func valueChain(h h3) {
	plus := h.Plus
	h.Swap()
	plus()
}

func deferredBoard(h h4) {
	defer h.Inc()
	h.Swap()
}

func main() {
	a := h1{lib.NewPtrIn()}
	deferred(a)
	println(a.Get())
	b := h1{lib.NewPtrIn()}
	value(b)
	println(b.Get())
	c := &h2{*lib.NewPtrIn()}
	deferredValueEmbed(c)
	println(c.Get())
	d := h3{lib.NewChain()}
	deferredChain(d)
	println(d.Get())
	e := h3{lib.NewChain()}
	valueChain(e)
	println(e.Get())
	f := h4{lib.NewBoard()}
	deferredBoard(f)
	println(f.Get())
}
