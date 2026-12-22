package main

import (
	"errors"
	"fmt"

	"go2cs/DelegateNames/alias"
	"go2cs/DelegateNames/lib"
)

type Handler func(string) string

func (h Handler) Invoke(s string) string { return "[" + h(s) + "]" }

type Invoker interface{ Invoke(string) string }

type Middle struct {
	Handler
	n int
}

type guard func()

func (g guard) Invoke() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errors.New(fmt.Sprint("recovered ", r))
		}
	}()
	g()
	return nil
}

type bits func() int

func (b bits) Clone() bits                  { return func() int { return b() + 1 } }
func (b bits) DynamicInvoke(n ...int) int   { return b() + len(n) }
func (b bits) GetInvocationList() []int     { return []int{b()} }
func (b bits) Method() string               { return fmt.Sprint("method ", b()) }
func (b bits) Target() int                  { return b() * 2 }
func (b bits) HasSingleTarget() bool        { return b() > 100 }
func (b bits) BeginInvoke(n int) int        { return b() - n }
func (b bits) EndInvoke(n int) int          { return b() + n }
func (b bits) Combine(c bits) int           { return b() + c() }
func (b bits) Remove(c bits) int            { return b() - c() }
func (b bits) RemoveAll(c bits) int         { return -c() }
func (b bits) CreateDelegate(n int) int     { return n }
func (b bits) EnumerateInvocationList() int { return 7 }
func (b bits) GetObjectData(n, m int) int   { return n + m }

func (b *bits) Reset() { *b = func() int { return 0 } }

func main() {
	h := Handler(func(s string) string { return s + s })
	fmt.Println(h.Invoke("a"), h("a"), Handler.Invoke(h, "b"))
	f := h.Invoke
	fmt.Println(f("c"))
	var i Invoker = h
	fmt.Println(i.Invoke("d"))
	g := i.Invoke
	fmt.Println(g("e"))
	p := &h
	fmt.Println(p.Invoke("f"), (*Handler).Invoke(p, "g"))

	m := Middle{Handler: h}
	fmt.Println(m.Invoke("h"), m.Handler.Invoke("i"), (&m).Invoke("j"))
	i = m
	fmt.Println(i.Invoke("k"))
	i = &m
	fmt.Println(i.Invoke("l"))
	mv := m.Invoke
	fmt.Println(mv("m"))

	fmt.Println(guard(func() { panic("boom") }).Invoke(), guard(func() {}).Invoke())
	defer func() { fmt.Println("deferred") }()
	func() {
		defer h.Invoke("n")
		defer guard(func() { fmt.Println("in guard") }).Invoke()
	}()

	b := bits(func() int { return 10 })
	fmt.Println(b.Clone()(), b.DynamicInvoke(1, 2), b.GetInvocationList(), b.Method(), b.Target(), b.HasSingleTarget())
	fmt.Println(b.BeginInvoke(1), b.EndInvoke(1), b.Combine(b), b.Remove(b), b.RemoveAll(b), b.CreateDelegate(3),
		b.EnumerateInvocationList(), b.GetObjectData(1, 2))
	target := b.Target
	fmt.Println(target())
	b.Reset()
	fmt.Println(b(), b.Target())

	lh := lib.Handler(func(s string) string { return s + "!" })
	fmt.Println(lh.Invoke("a"), lh.Target())
	i = lh
	fmt.Println(i.Invoke("b"))
	var li lib.Invoker = h
	fmt.Println(li.Invoke("c"))
	lm := struct{ lib.Handler }{lh}
	fmt.Println(lm.Invoke("d"), lm.Target())

	more(h)
	alias.Run()
	names()
}
