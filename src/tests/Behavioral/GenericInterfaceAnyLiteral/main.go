package main

import "fmt"

// TypedLimiter is a generic interface; a method of an instantiation of it takes the type argument `any` here, so a
// Go string literal passed to it lands in an any slot.
type TypedLimiter[T any] interface {
	When(item T) int
	Forget(item T)
}

// Limiter embeds the instantiation: its methods are the generic interface's own.
type Limiter interface {
	TypedLimiter[any]
}

type counter struct{ seen []string }

func (c *counter) When(item any) int {
	s, ok := item.(string)
	c.seen = append(c.seen, fmt.Sprintf("%T:%v", item, item))
	if ok {
		return len(s)
	}
	return -1
}

func (c *counter) Forget(item any) { c.seen = append(c.seen, fmt.Sprintf("forget %T:%v", item, item)) }

// Plain is a non-generic interface with an any parameter (control).
type Plain interface{ When(item any) int }

// Box is a generic struct whose method takes an any parameter (control).
type Box[T any] struct{ notes []any }

func (b *Box[T]) Set(v any) { b.notes = append(b.notes, v) }

// Put is a generic func with an any parameter (control).
func Put[T any](t T, label any) string { return fmt.Sprintf("%v=%T:%v", t, label, label) }

func main() {
	c := &counter{}

	var l TypedLimiter[any] = c
	fmt.Println(l.When("xyz"))
	l.Forget("abc")

	var e Limiter = c
	fmt.Println(e.When("embedded"))
	e.Forget("gone")

	var p Plain = c
	fmt.Println(p.When("plain"))

	b := &Box[int]{}
	b.Set("boxed")
	fmt.Printf("%T:%v\n", b.notes[0], b.notes[0])

	fmt.Println(Put[int](1, "w"))

	for _, s := range c.seen {
		fmt.Println(s)
	}
}
