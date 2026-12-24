package main

import (
	"fmt"
	"time"
)

// A named constant, or an operation over one, passed to a parameter of a defined string or number type by a deferred call.

type label string

type level int

type ratio float64

const prefix = "x"

const typedLabel label = "t"

const plainText string = "p"

const depth = 3

const half = 0.5

type H struct{ s string }

func (h *H) label(n label)          { fmt.Println("label", h.s, n) }
func (h H) val(n label)             { fmt.Println("val", n) }
func (h *H) two(n label, l level)   { fmt.Println("two", n, l) }
func (h *H) rat(r ratio, s string)  { fmt.Println("rat", r, s) }
func (h *H) many(a int, n ...label) { fmt.Println("many", a, n) }
func (h *H) res(n label) error      { fmt.Println("res", n); return nil }
func tail(n ...label)               { fmt.Println("tail", len(n), n) }
func free(n label)                  { fmt.Println("free", n) }

type labeler interface{ label(n label) }

func constants(h *H, s string) {
	var i labeler = h
	defer h.label(prefix)
	defer h.label(prefix + "y")
	defer h.label("z" + prefix)
	defer h.label(prefix + prefix)
	defer h.label((prefix))
	defer h.label(typedLabel)
	defer h.label(typedLabel + "u")
	defer h.label(label(s))
	defer h.label(label(plainText))
	defer h.label(time.RFC822)
	defer h.label(time.Kitchen + "!")
	defer h.val(prefix)
	defer h.two(prefix, depth)
	defer h.two("a", depth+1)
	defer h.rat(half, prefix)
	defer h.rat(half*2, plainText)
	defer h.many(1, prefix, "b", prefix+"c")
	defer h.res(prefix)
	defer h.many(1, "a", "b")
	defer tail("a", "", "c", "d"+"e")
	defer free(prefix)
	defer i.label(prefix)
	defer func(n label) { fmt.Println("lit", n) }(prefix)
	defer func(n label) { fmt.Println("lit", n) }(prefix + "w")
}

func labels() {
	constants(&H{"h"}, "s")
	c := make(chan bool)
	go func(n label) { fmt.Println(n); c <- true }(prefix)
	<-c
	h := &H{"g"}
	go func() { h.label(prefix); c <- true }()
	<-c
}
