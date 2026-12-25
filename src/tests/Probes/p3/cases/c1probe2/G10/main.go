// P3 probe G10: a pointer-receiver method that selects nothing, type not instantiated at home.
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

func (b *Box[S, P]) Size() int { return 1 }

func main() { fmt.Println(Call[item](&item{"a"})) }
