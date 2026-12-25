// P3 probe N2: a selected type beside an unselected type with the same parameter names.
package main

import "fmt"

type Namer interface{ Name() string }

type item struct{ n string }

func (i *item) Name() string { return i.n }

type Box[S any, P interface {
	*S
	Namer
}] struct{ s S }

func (b *Box[S, P]) Name() string { return P(&b.s).Name() }

type Bag[S any, P interface {
	*S
	Namer
}] struct{ s S }

func main() {
	b := Box[item, *item]{item{"a"}}
	fmt.Println(b.Name())
}
