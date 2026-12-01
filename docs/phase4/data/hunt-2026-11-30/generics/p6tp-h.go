package main

import "fmt"

type Stringer interface{ String() string }

type ID int

func (i ID) String() string { return fmt.Sprint("id", int(i)) }

type Ref struct{ n int }

func (r *Ref) String() string { return fmt.Sprint("ref", r.n) }

type Bag[T Stringer] struct{ xs []T }

func (b Bag[T]) Names() []string {
	f := T.String
	var out []string
	for _, x := range b.xs {
		out = append(out, f(x), x.String())
	}
	return out
}

type Box[T Stringer] struct{ x T }

func (b Box[T]) Name() string { return T.String(b.x) }

func main() {
	fmt.Println(Bag[ID]{[]ID{5, 6}}.Names(), Bag[*Ref]{[]*Ref{{7}}}.Names())
	fmt.Println(Box[ID]{3}.Name())
}
