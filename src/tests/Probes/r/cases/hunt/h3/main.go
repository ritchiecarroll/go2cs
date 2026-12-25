package main

import (
	"fmt"

	"example.com/h3/loggers"
)

type base struct{ Deep loggers.Logger }

type app struct {
	base
	Log  loggers.Logger
	logs []loggers.Logger
	next *app
	n    int
}

type gen[T any] struct {
	Log loggers.Logger
	v   T
}

func (g *gen[T]) read() {
	x := g.Log
	x.Println("genericReceiver", 1)
}

func (a *app) receiver() {
	x := a.Log
	x.Println("receiver", 1)
	y := a.logs[0]
	y.Println("receiverElement", 1)
	z := a.Deep
	z.Println("receiverPromoted", 1)
}

func (a *app) boxed() *int {
	x := a.Log
	x.Println("boxedReceiver", 1)
	return &a.n
}

func (a *app) closure() {
	f := func() {
		x := a.Log
		x.Println("closureReceiver", 1)
	}
	f()
}

func (a *app) deferred() {
	defer func() {
		x := a.Log
		x.Println("deferredReceiver", 1)
	}()
	x := a.Log
	x.Println("besideDefer", 1)
}

func param(p *app) {
	x := p.Log
	x.Println("param", 1)
	func() {
		x := p.Log
		x.Println("paramInClosure", 1)
	}()
}

func reassigned(p *app) {
	p = p.next
	x := p.Log
	x.Println("reassigned", 1)
}

func rebound(p *app) {
	q := p
	x := q.Log
	x.Println("rebound", 1)
}

func escaping(p *app) (r *app) {
	x := p.Log
	x.Println("escaping", 1)
	go func(c *app) { _ = c }(p)
	r = p
	y := r.Log
	y.Println("namedResult", 1)
	return
}

func literal(a *app) {
	f := func(c *app) {
		x := c.Log
		x.Println("literalParam", 1)
	}
	f(a)
}

func pointerToPointer(p **app) {
	x := (*p).Log
	x.Println("pointerToPointer", 1)
}

func main() {
	a := &app{Log: loggers.New("> ")}
	a.Deep, a.logs, a.next = a.Log, []loggers.Logger{a.Log}, a
	(&gen[int]{Log: a.Log}).read()
	a.receiver()
	fmt.Println(*a.boxed())
	a.closure()
	a.deferred()
	param(a)
	reassigned(a)
	rebound(a)
	escaping(a)
	literal(a)
	pointerToPointer(&a)
	anon := &struct{ L loggers.Logger }{a.Log}
	x := anon.L
	x.Println("anonymous", 1)
}
