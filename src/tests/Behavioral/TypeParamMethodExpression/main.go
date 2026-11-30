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

func main() {
	fmt.Println(Names([]ID{1, 2}), Names([]Name{{"a"}}), Names([]*Ref{{3}}))
	fmt.Println(Apply(ID(7)), Apply(Name{"b"}), Apply[fmt.Stringer](ID(8)))
	fmt.Println(Total([]Box{{2}, {3}}, 10))
}
