// P3 probe T1: a type selected by a named constraint beside an inline-idiom type with the same parameter.
package main

import "fmt"

type Namer interface{ Name() string }

type item struct{ n string }

func (i *item) Name() string { return i.n }

type PN[S any] interface {
	*S
	Namer
}

type Box[S any, P PN[S]] struct{ s S }

func (b *Box[S, P]) Name() string { return P(&b.s).Name() }

type Bag[S any, P interface {
	*S
	Namer
}] struct{ s S }

func (g Bag[S, P]) Size() int { return 1 }

func (g *Bag[S, P]) Ptr() P { return P(&g.s) }

func main() {
	b := Box[item, *item]{item{"a"}}
	fmt.Println(b.Name())
}
