// P3 probe T2: a type selected by a named constraint whose receivers rename its parameters.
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

func (b *Box[A, B]) Name() string { return B(&b.s).Name() }

func (b Box[A, B]) Size() int { return 1 }

func (b *Box[A, B]) Ptr() B { return B(&b.s) }

func main() {
	b := Box[item, *item]{item{"a"}}
	fmt.Println(b.Name(), b.Size(), b.Ptr().Name())
}
