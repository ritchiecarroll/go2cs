// P3 probe G2: pointer receiver, receiver type parameters renamed.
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

func (b *Box[A, B]) Do() string { return "box " + B(&b.s).Name() }

func main() { fmt.Println(Call[item](&item{"a"})) }
