package main

import "fmt"

// A keyword inside a longer name, and a keyword looked up by its name. C# writes such a name with an `@` in front, which
// stands neither in the middle of a name nor in Go's name of the thing.

// 1. A constraint: the name of the hidden type parameter and of the pair for each type argument end in it.
type object[T any] interface {
	*T
	Set(s string)
	Text() string
}
type operator interface{ Text() string }
type sealed interface {
	Text() string
	Len() int
}

type params struct{ s string }

func (p *params) Set(s string) { p.s = s }
func (p *params) Text() string { return "params " + p.s }

type event string

func (e event) Text() string { return "event " + string(e) }
func (e event) Len() int     { return len(e) }

func build[T any, P object[T]](s string) T {
	var v T
	P(&v).Set(s)
	return v
}

func text[T operator](v T) string { return v.Text() }

// The constraint handed on is another keyword.
func both[T sealed](v T) string { return fmt.Sprint(text(v), v.Len()) }

type holder[T operator] struct{ v T }

func (h holder[T]) Text() string { return "in " + h.v.Text() }

func (h *holder[T]) put(v T) (s string) {
	defer func() { s = h.v.Text() }()
	h.v = v
	return
}

// 2. An empty struct embedded, or a field, beside another field.
type static struct{}

func (s *static) Size() int { return 0 }

type foreach struct {
	static
	n int32
}
type in struct {
	params static
	n      int32
}
type measured interface{ Size() int }

// 3. A type, and further down a variable of its name.
type do struct {
	base
	n int
}
type base struct{ n int }

func (b *base) Inc() int { b.n++; return b.n }

func shadowed() {
	b := &do{n: 1}
	fmt.Println(b.base.Inc(), b.Inc())
	p := &b.base
	p.n = 5

	do := &foreach{n: 2}
	fmt.Println(b.base.n, do.Size(), do.n)
}

func composedNames() {
	v := build[params]("a")
	fmt.Println(v.Text(), text(&v), text(event("b")), both(event("cd")))
	h := &holder[*params]{&v}
	fmt.Println(h.Text(), h.put(&params{"e"}), text(h), text(*h), text(holder[event]{"f"}))

	x, z := foreach{n: 1}, in{n: 3}
	fmt.Println(x.static.Size(), x.Size(), z.params.Size())
	x.static = static{}
	z.params = static{}
	q := &x
	q.static = static{}
	size := x.static.Size
	fmt.Println(q.static.Size(), q.Size(), size(), measured(q).Size(), measured(&z.params).Size(), x.n, z.n)

	shadowed()
}
