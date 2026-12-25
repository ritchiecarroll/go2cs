// P3 probe N1: a selected type whose receivers rename its parameters.
package main

import "fmt"

type Namer interface{ Name() string }

type item struct{ n string }

func (i *item) Name() string { return i.n }

type Box[S any, P interface {
	*S
	Namer
}] struct{ s S }

func (b *Box[A, B]) Name() string { return B(&b.s).Name() }

func (b Box[A, B]) Size() int { return 1 }

func (b *Box[A, B]) Ptr() B { return B(&b.s) }

func main() {
	b := Box[item, *item]{item{"a"}}
	fmt.Println(b.Name(), b.Size(), b.Ptr().Name())
}
