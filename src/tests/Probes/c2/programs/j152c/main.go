package main

import (
	"fmt"
	"time"
)

type name string

type level int

type ratio float64

const prefix = "x"

const typed name = "t"

const plain string = "p"

const depth = 3

const half = 0.5

type H struct{ s string }

func (h *H) name(n name)           { fmt.Println("name", h.s, n) }
func (h H) val(n name)             { fmt.Println("val", n) }
func (h *H) two(n name, l level)   { fmt.Println("two", n, l) }
func (h *H) rat(r ratio, s string) { fmt.Println("rat", r, s) }
func (h *H) many(a int, n ...name) { fmt.Println("many", a, n) }
func (h *H) res(n name) error      { fmt.Println("res", n); return nil }
func free(n name)                  { fmt.Println("free", n) }

type namer interface{ name(n name) }

func work(h *H, s string) {
	var i namer = h
	defer h.name(prefix)
	defer h.name(prefix + "y")
	defer h.name("z" + prefix)
	defer h.name(prefix + prefix)
	defer h.name((prefix))
	defer h.name(typed)
	defer h.name(typed + "u")
	defer h.name(name(s))
	defer h.name(name(plain))
	defer h.name(time.RFC822)
	defer h.name(time.Kitchen + "!")
	defer h.val(prefix)
	defer h.two(prefix, depth)
	defer h.two("a", depth+1)
	defer h.rat(half, prefix)
	defer h.rat(half*2, plain)
	defer h.many(1, prefix, "b", prefix+"c")
	defer h.res(prefix)
	defer free(prefix)
	defer i.name(prefix)
	defer func(n name) { fmt.Println("lit", n) }(prefix)
	defer func(n name) { fmt.Println("lit", n) }(prefix + "w")
}

func main() {
	work(&H{"h"}, "s")
	c := make(chan bool)
	go func(n name) { fmt.Println(n); c <- true }(prefix)
	<-c
	h := &H{"g"}
	go func() { h.name(prefix); c <- true }()
	<-c
}
