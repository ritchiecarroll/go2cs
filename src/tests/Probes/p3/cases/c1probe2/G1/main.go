// P3 probe G1: the SF1 fixture. A value-receiver method selects through the receiver's P.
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

func (b Box[S, P]) Do() string { return "box " + P(&b.s).Name() }

func main() { fmt.Println(Call[item](&item{"a"})) }
