package main

import (
	"errors"
	"fmt"
	"io"
)

type Speaker interface {
	Speak() string
	Say(n int, s ...string)
}

type H struct{ Speaker }

type D struct{ h *H }

type Num int

func (n Num) Get() int   { return int(n) }
func (n *Num) Set(v int) { *n = Num(v) }

type S struct{ a, b int }

func (s S) Sum() int { return s.a + s.b }

type E struct{ S }
type EP struct{ *S }

var s0 Speaker

var inVar = func() { f := s0.Speak; _ = f }
var inNested = func() func() { return func() { f := s0.Speak; _ = f } }

func toParameter(s Speaker, f func() string) { f = s.Speak }
func named(s Speaker) (f func() string) {
	defer func() { fmt.Println("named result", recover(), f == nil) }()
	f = s.Speak
	return nil
}
func get(s Speaker) Speaker { fmt.Println("get"); return s }

type G[T any] interface{ Get() T }

func genIface[T any](g G[T]) { f := g.Get; _ = f }

// methodValues takes a method value from a nil interface and does not use it. Go panics where it is taken.
func methodValues() {
	var s Speaker
	var h H
	p := &h
	try("local", func() { f := s.Speak; _ = f })
	try("local variadic", func() { f := s.Say; _ = f })
	try("blank", func() { _ = s.Speak })
	try("blank paren", func() { _ = (s.Speak) })
	try("pointer", func() { f := p.Speak; _ = f })
	try("explicit", func() { f := p.Speaker.Speak; _ = f })
	try("deep", func() { d := D{p}; f := d.h.Speak; _ = f })
	try("deep nil", func() { d := D{}; f := d.h.Speak; _ = f })
	try("var", func() { var f = s.Speak; _ = f })
	try("var typed", func() { var f func() string = s.Speak; _ = f })
	try("var blank", func() { var _ = s.Speak })
	try("two", func() { f, g := s.Speak, 1; _, _ = f, g })
	try("two used", func() { f, g := s.Speak, 1; _ = f; fmt.Println(g) })
	try("assigned", func() { var f func() string; f = s.Speak; _ = f })
	try("reassigned", func() { f := p.Speaker; _ = f; g := s.Speak; g = nil; _ = g })
	try("used", func() { f := s.Speak; fmt.Println(f != nil) })
	try("compare", func() { x := s.Speak == nil; _ = x })
	try("conversion", func() { type F func() string; f := F(s.Speak); _ = f })
	try("any", func() { var a any = s.Speak; _ = a })
	try("call operand", func() { f := get(s).Speak; _ = f })
	try("method expr", func() { f := Speaker.Speak; _ = f; fmt.Println("ok") })
	try("map", func() { m := map[string]Speaker{}; f := m["a"].Speak; _ = f })
	try("slice", func() { m := []Speaker{nil}; f := m[0].Speak; _ = f })
	try("error", func() { var e error; f := e.Error; _ = f })
	try("error ok", func() { e := errors.New("x"); f := e.Error; _ = f })
	try("closer", func() { var c io.Closer; f := c.Close; _ = f })
	try("assert", func() { var c any; f := c.(Speaker).Speak; _ = f })
	try("package var", inVar)
	try("nested", inNested())
	try("param", func() { toParameter(nil, nil) })
	try("named", func() { named(nil) })
	try("generic iface", func() { genIface[int](nil) })
	try("dead use", func() {
		const debug = false
		f := s.Speak
		if debug {
			fmt.Println(f())
		}
	})
	try("captured", func() { f := s.Speak; g := func() { f() }; _ = g })
	try("written by a closure", func() { var f func() string; g := func() { f = s.Speak }; g(); _ = f })
	var n *Num
	try("pointer to value method", func() { f := n.Get; _ = f })
	try("pointer method", func() { f := n.Set; _ = f })
	var sp *S
	try("struct value method", func() { f := sp.Sum; _ = f })
	var ep EP
	var e *E
	try("promoted value method", func() { f := ep.Sum; _ = f })
	try("promoted through nil", func() { f := e.Sum; _ = f })
	try("blank value method", func() { _ = sp.Sum })
}
