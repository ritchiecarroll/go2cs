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
}
