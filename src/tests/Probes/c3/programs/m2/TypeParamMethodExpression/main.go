package main

import (
	"fmt"
	"strconv"
)

type Stringer interface{ String() string }

type ID int

func (i ID) String() string { return "id" + strconv.Itoa(int(i)) }

type Name struct{ s string }

func (n Name) String() string { return "name:" + n.s }

type Ref struct{ n int }

func (r *Ref) String() string { return "ref" + strconv.Itoa(r.n) }

type Sizer interface {
	Size(scale int) int
}

type Box struct{ w int }

func (b Box) Size(scale int) int { return b.w * scale }

// A method expression on a type parameter, stored and called.
func Names[T Stringer](xs []T) []string {
	f := T.String
	out := make([]string, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

// Called directly, with a constraint from another package.
func Apply[T fmt.Stringer](x T) string { return T.String(x) }

// With an argument beyond the receiver.
func Total[T Sizer](xs []T, scale int) int {
	size := T.Size
	sum := 0
	for _, x := range xs {
		sum += size(x, scale)
	}
	return sum
}

// Inside a generic type's method, where a pointer type argument (Bag[*Ref]) carries a shape witness.
type Bag[T Stringer] struct{ xs []T }

func (b Bag[T]) Names() []string {
	f := T.String
	out := make([]string, 0, len(b.xs))
	for _, x := range b.xs {
		out = append(out, f(x))
	}
	return out
}

func (b Bag[T]) First() string { return T.String(b.xs[0]) }

func main() {
	fmt.Println(Names([]ID{1, 2}), Names([]Name{{"a"}}), Names([]*Ref{{3}}))
	fmt.Println(Apply(ID(7)), Apply(Name{"b"}), Apply[fmt.Stringer](ID(8)))
	fmt.Println(Total([]Box{{2}, {3}}, 10))
	refs := Bag[*Ref]{[]*Ref{{4}, {5}}}
	ids := Bag[ID]{[]ID{6}}
	fmt.Println(refs.Names(), refs.First(), ids.Names(), ids.First())
}
