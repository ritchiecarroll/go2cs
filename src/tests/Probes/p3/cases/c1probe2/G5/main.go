// P3 probe G5: a method forwards its receiver's P to a witnessed generic function.
package main

import "fmt"

type Namer interface{ Name() string }

type item struct{ n string }

func (i *item) Name() string { return i.n }

func Call[S any, P interface {
	*S
	Namer
}](s *S) string {
	return P(s).Name()
}

type Box[S any, P interface {
	*S
	Namer
}] struct{ s S }

func (b Box[S, P]) Fwd() string { return Call[S, P](&b.s) }

func main() { fmt.Println(Call[item](&item{"a"})) }
