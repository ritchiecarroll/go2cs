// The constraint, the generic and the type argument in three packages, with a constraint on the unnamed parameter too.
package main

import (
	"fmt"
	"time"

	"UnnamedConstraintParameter/api"
	"UnnamedConstraintParameter/over"
)

type Crate[E any] struct{ E E }
type Count2 struct{ n int }
type Holds[E any] struct {
	api.Has
	E E
}

func (b Crate[E]) Name() string { return fmt.Sprintf("box %v", b.E) }
func (p *Count2) Name() string  { p.n++; return fmt.Sprint("p", p.n) }

func Marks[T api.Marker[U], U fmt.Stringer](t T, u U) string { return t.Name() + "/" + u.String() }

func packages() {
	f := Said(func() string { return "f" })
	b := Crate[int]{3}
	p := &Count2{}
	fmt.Println(over.M(f, time.Second), over.M(b, time.Second), over.M(p, time.Monday), Marks(f, time.Second), Marks(b, time.Second), Marks(p, time.Monday))
	fmt.Println(over.F(f, 1), over.F(b, 1), over.F(b, "s"), over.F(p, "s"), over.F(p, 1))
	fmt.Println(over.N(f, 1), over.N(b, 1), over.N(b, "s"), over.N(p, "s"))
	fmt.Println(over.Outer(f, 1), over.Outer(b, 1), over.Outer(b, "s"), over.Outer(p, "s"))
	r := (&over.Reg[*Count2, string]{}).Add(p).Add(p)
	q := (&over.Reg[Crate[int], string]{}).Add(b)
	fmt.Println(r.All(), q.All(), p.n)
	fmt.Println(over.H(api.Has{}, 1), over.H(Holds[int]{}, 1), over.H(Holds[int]{}, "s"), over.H(&Holds[int]{}, "s"))
}
