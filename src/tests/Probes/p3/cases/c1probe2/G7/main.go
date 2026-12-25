// P3 probe G7: the SF1 fixture with the type instantiated at home.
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

func main() {
	fmt.Println(Call[item](&item{"a"}), Box[item, *item]{s: item{"x"}}.Do())
}
