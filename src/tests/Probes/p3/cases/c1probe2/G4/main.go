// P3 probe G4: a field of the pointer-method type.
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

type Holder[S any, P interface {
	*S
	Namer
}] struct{ p P }

func (h Holder[S, P]) Do() string { return h.p.Name() }

func main() { fmt.Println(Call[item](&item{"a"})) }
