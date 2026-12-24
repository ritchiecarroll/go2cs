package main

import "fmt"

// An unnamed struct over type parameters, first written by an unexported function or as the field of an unexported generic
// struct, and named by an exported one after it.

type queue[T any] struct {
	Items []struct {
		V T
		M mile
	}
	at struct{ K T }
}

func (q *queue[T]) push(v T) {
	q.Items = append(q.Items, struct {
		V T
		M mile
	}{v, 1})
}

func take[T any](p *struct{ Q T }) T { return p.Q }

func First2[T ~int](v T) int { x := struct{ Q T }{v}; return int(take(&x)) }

func Hold2[T any](v T) *struct{ Q T } { return &struct{ Q T }{v} }

func Last[E any](v ...E) struct {
	V E
	M mile
} {
	var q queue[E]
	for _, x := range v {
		q.push(x)
	}
	return q.Items[len(q.Items)-1]
}

func swap[A, B any](p *struct {
	X A
	Y B
}) (B, A) {
	return p.Y, p.X
}

type Couple[A, B any] struct {
	In struct {
		X A
		Y B
	}
}

func (p Couple[A, B]) Swapped() (B, A) { return swap(&p.In) }

func (p Couple[A, B]) Get() struct {
	X A
	Y B
} {
	return p.In
}

func Rev[B, A any](a A, b B) struct {
	X A
	Y B
} {
	return struct {
		X A
		Y B
	}{a, b}
}

func Vals[T any](v ...T) struct {
	A []T
	B mile
} {
	return struct {
		A []T
		B mile
	}{v, 1}
}

type Table[T any] struct {
	Rows []struct{ K T }
	in   struct{ H T }
}

func (g Table[T]) In() struct{ H T } { return g.in }

func (g *Table[T]) add(k T) { g.Rows = append(g.Rows, struct{ K T }{k}) }

func generics() {
	fmt.Println(First2(1), Hold2("s").Q, *Hold2(2), Last(1, 2).V, Last("a").M, Vals(1, 2))
	var p Couple[int, string]
	p.In.X, p.In.Y = 1, "y"
	fmt.Println(p.Swapped())
	fmt.Println(p.Get(), Rev[bool]("a", true).Y)
	p.In = p.Get()
	fmt.Printf("%T %v\n", Rev[bool]("a", true), p)
	var g Table[string]
	g.add("k")
	fmt.Println(g, g.In())
}
