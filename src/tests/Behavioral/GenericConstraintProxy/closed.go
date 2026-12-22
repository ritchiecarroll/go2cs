// A constraint closed over the call's own type arguments, over a slice of pointers, a generic element, and a method only
// the declaring package can name, which the argument is given by embedding that package's type or is itself that type.
package main

import (
	"fmt"

	"GenericConstraintProxy/lib"
)

type moverBy[T any] interface{ MoveBy(T) }

func (i *item) MoveBy(d int) { i.n += d }

func firstOf[T any, M moverBy[T]](ms []M, d T) M {
	for _, m := range ms {
		m.MoveBy(d)
	}
	return ms[0]
}

type setter[T any] interface{ Set(T) }

type cell[E any] struct{ e E }

func (c *cell[E]) Set(v E) { c.e = v }

func fill[T any, S setter[T]](s S, v T) S { s.Set(v); return s }

type own struct {
	lib.Base
	name string
}

func (o *own) Before(p *own) bool { return o.name < p.name }

type held struct{ *lib.Base }

type marked struct{ own }

func closed() {
	a, b := &item{1}, &item{2}
	fmt.Println(firstOf([]*item{a, b}, 1000) == a, a.n, b.n)
	fmt.Println(fill(&cell[int]{}, 5).e, fill(&cell[string]{}, "x").e)

	o := &own{name: "o"}
	fmt.Println(lib.Use[int](o, 5))
	fmt.Println(lib.Last(o, 6), o.Sum)
	h := &held{&lib.Base{Sum: 10}}
	fmt.Println(lib.Last(h, 1), h.Sum, lib.Last(*h, 1), h.Sum)
	m := &marked{}
	fmt.Println(lib.Mark(m), lib.Mark(m), m.Sum, lib.Mark(&held{two()}))
	fmt.Println(lib.Mark(two()), lib.Last(two(), 7))
	fmt.Println(lib.Zeroed(o))
	fmt.Println(lib.Zeroed(held{two()}))
	fmt.Println(lib.Zeroed(two()))
	fmt.Println(lib.ZeroedOf(m, 3))
	fmt.Println(lib.First(o, &own{name: "a"}).name, o.Sum)
}

func two() *lib.Base { return &lib.Base{Sum: 2} }
