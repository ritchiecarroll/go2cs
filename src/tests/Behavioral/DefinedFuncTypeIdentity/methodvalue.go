package main

import "fmt"

// NF has a method, and its signature is the one a method value of counter.Get has. Go types a
// `:=` local from that method value with the UNNAMED signature func() int, never with NF.
type NF func() int

func (f NF) Peek() int { return f() + 100 }

type counter struct{ n int }

func (c counter) Get() int { return c.n }

func seven() int { return 7 }

func useNF(f NF) int { return f.Peek() }

// stateFn names itself, so its signature has no structural C# delegate: a local from lexStart keeps
// the named delegate. It has a method too, the shape the method-value rows share.
type lexer struct{ steps int }

type stateFn func(*lexer) stateFn

func (s stateFn) Name() string { return "state" }

func lexStart(l *lexer) stateFn { l.steps++; return lexEnd }
func lexEnd(l *lexer) stateFn   { l.steps += 10; return nil }

// Middleware names another func type, not itself: its signature is written structurally, so a local
// from loud keeps the unnamed type Go gives it, as tg does.
type innerHandler func(int) string

type Middleware func(innerHandler) innerHandler

func (m Middleware) Name() string { return "middleware" }

func loud(h innerHandler) innerHandler {
	return func(n int) string { return h(n) + "!" }
}

func echo(n int) string { return fmt.Sprint(n) }

// ping and pong lead back to each other: a local from pingStart keeps the named delegate, as st does.
type ping func(*lexer) pong

type pong func(*lexer) ping

func pingStart(l *lexer) pong { l.steps += 100; return pongEnd }
func pongEnd(l *lexer) ping   { l.steps += 1000; return nil }

func methodValueLocals() {
	c := counter{4}
	tg := c.Get
	fmt.Printf("method value local: %%T=%T\n", tg)
	switch any(tg).(type) {
	case NF:
		fmt.Println("method value local switch: NF")
	case func() int:
		fmt.Println("method value local switch: unnamed")
	}
	var f func() int = tg
	fs := []func() int{tg}
	fmt.Println("method value local uses", tg(), f(), fs[0](), NF(tg)(), NF(tg).Peek(), useNF(tg))

	sv := seven
	fmt.Printf("func local: %%T=%T %d\n", sv, sv())
	var g func() int = sv
	fmt.Println("func local uses", g(), []func() int{sv}[0](), NF(sv).Peek())

	// The control: a self-referential signature keeps the named delegate and still runs.
	l := &lexer{}
	st := lexStart
	for st != nil {
		st = st(l)
	}
	fmt.Println("state machine", l.steps)

	mw := loud
	fmt.Printf("middleware local: %%T=%T\n", mw)
	switch any(mw).(type) {
	case Middleware:
		fmt.Println("middleware local switch: Middleware")
	case func(innerHandler) innerHandler:
		fmt.Println("middleware local switch: unnamed")
	}
	var wrap func(innerHandler) innerHandler = mw
	wraps := []func(innerHandler) innerHandler{mw}
	fmt.Println("middleware local uses", mw(echo)(1), wrap(echo)(2), wraps[0](echo)(3), Middleware(mw).Name())

	// The control: two func types that lead back to each other keep the named delegate and still run.
	pp := pingStart
	nx := pp(l)
	for nx != nil {
		pp = nx(l)
		nx = nil
		if pp != nil {
			nx = pp(l)
		}
	}
	fmt.Println("ping pong", l.steps)
}
