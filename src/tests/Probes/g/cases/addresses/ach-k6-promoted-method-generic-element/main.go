// Witness K6: a promoted pointer method (`Bump`, from an embedded Base) called on a generic struct value reached
// through a pointer field or an array element: the C# emits the type argument as an expression, CS1525.
// Go prints:
//   ptrfield 10
//   array 10
package main

import "fmt"

type Base struct{ k int }

func (b *Base) Bump() { b.k += 10 }

type G[T any] struct {
	Base
	n int
	t T
}

type Inner struct{ f G[int] }
type R struct{ p *Inner }

type GA [2]G[int]
type RA struct{ f GA }

func main() {
	r := R{p: &Inner{f: G[int]{n: 1}}}
	r.p.f.Bump()
	fmt.Println("ptrfield", r.p.f.k)

	a := RA{}
	a.f[1].Bump()
	fmt.Println("array", a.f[1].k)
}
