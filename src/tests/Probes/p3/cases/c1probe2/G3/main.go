// P3 probe G3: the selection sits in a func literal, a defer and a method value.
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

func (b Box[S, P]) Lit() string {
	f := func() string { return P(&b.s).Name() }

	return f()
}

func (b Box[S, P]) Def() {
	defer P(&b.s).Name()
}

func (b Box[S, P]) Val() func() string {
	return P(&b.s).Name
}

func main() { fmt.Println(Call[item](&item{"a"})) }
