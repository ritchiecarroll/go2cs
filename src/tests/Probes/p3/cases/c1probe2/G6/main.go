// P3 probe G6: allowed shapes. A method converts P to the interface, the type is instantiated at home.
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

func (b Box[S, P]) Via() string {
	var n Namer = P(&b.s)

	return "via " + n.Name()
}

func (b Box[S, P]) Ptr() P { return P(&b.s) }

func (b Box[S, P]) Size() int { return 1 }

func main() {
	b := Box[item, *item]{s: item{"x"}}
	fmt.Println(Call[item](&item{"a"}), b.Via(), b.Ptr().Name(), b.Size())
}
