// Program EqualInlineConstraints hands a type parameter from one generic declaration to another whose constraint, written in
// place, is the same one, as arrow-go does: in Go the two are one type. Its methods rename their receiver's type
// parameters, and its constraints have a union of a number and a struct beside a method.
package main

import (
	"fmt"

	"EqualInlineConstraints/lib"
)

type Small int32

func (a Small) Add(b Small) Small { return a + b }

func (a Small) Less(b Small) bool { return a < b }

type Wide struct{ hi, lo int64 }

func (a Wide) Add(b Wide) Wide { return Wide{a.hi + b.hi, a.lo + b.lo} }

type Cell struct{ n int }

func (c *Cell) Add(d *Cell) *Cell { return &Cell{c.n + d.n} }

func fold[K comparable, N interface{ Add(N) N }](m map[K]N, zero N) N {
	for _, v := range m {
		zero = zero.Add(v)
	}
	return zero
}

func sum[T interface{ Add(T) T }](a, b T) T { return a.Add(b) }

func total[E interface{ Add(E) E }](xs ...E) (r E) {
	for i, x := range xs {
		if i == 0 {
			r = x
		} else {
			r = sum(r, x)
		}
	}
	return
}

type Acc[V interface{ Add(V) V }] struct{ v []V }

func (a *Acc[V]) Put(x V) { a.v = append(a.v, sum(x, x)) }

func (a *Acc[W]) Total() W { return total(a.v...) }

func (a *Acc[W]) Fold(z W) W {
	m := map[int]W{}
	for i, v := range a.v {
		m[i] = v
	}
	return fold(m, z)
}

func larger[T interface {
	Less(T) bool
	Add(T) T
}](a, b T) T {
	if a.Less(b) {
		return sum(b, b)
	}
	return a
}

// A method that renames the type parameters of its receiver, under a named constraint.

type Adder[T any] interface{ Add(T) T }

func named[T Adder[T]](a, b T) T { return a.Add(b) }

type List[V Adder[V]] struct{ v []V }

func (l *List[V]) Put(x V) { l.v = append(l.v, named(x, x)) }

func (l *List[W]) First() W { return named(l.v[0], l.v[0]) }

func (l *List[W]) Copy() *List[W] { return &List[W]{v: append([]W(nil), l.v...)} }

type Keyed[K comparable, V Adder[V]] struct {
	k K
	l List[V]
}

func (t *Keyed[X, Y]) Put(x X, y Y) Y { t.k = x; t.l.Put(y); return named(t.l.First(), y) }

// A union of a number and a struct beside the method, in a constraint of its own and in one that embeds it.

type Kinds interface{ Small | Wide }

type Num[T Kinds] interface{ Add(T) T }

type Whole[T any] interface {
	Small | Wide
	Add(T) T
}

func whole[T Whole[T]](a, b T) T { return a.Add(b) }

func both[T interface {
	Num[T]
	Kinds
}](a, b T) T {
	return a.Add(b)
}

func through[T Kinds](a Num[T], b T) T { return a.Add(b) }

type Column[T interface {
	Num[T]
	Kinds
}] struct{ v []T }

func (c *Column[T]) Put(x T) { c.v = append(c.v, both(x, x)) }

type Str string

func (a Str) From(n int) Str { return Str(fmt.Sprint(string(a), n)) }

type Tag int

func (t Tag) ID() string { return fmt.Sprint("id", int(t)) }

func (t Tag) Name() string { return fmt.Sprint("tag", int(t)) }

func (t Tag) Add(u Tag) Tag { return t*10 + u }

func main() {
	fmt.Println(sum(Small(1), 2), sum(Wide{1, 2}, Wide{3, 4}), larger(Small(3), 4), larger(Small(5), 4))

	var s Acc[Small]
	s.Put(3)
	s.Put(5)

	var w Acc[Wide]
	w.Put(Wide{1, 1})

	fmt.Println(s, w, s.Total(), w.Total(), s.Fold(100))

	var c Acc[*Cell]
	c.Put(&Cell{4})
	c.Put(&Cell{6})
	fmt.Println(c.Total().n, c.Fold(&Cell{1}).n, sum(&Cell{1}, &Cell{2}).n)

	var l List[*Cell]
	l.Put(&Cell{4})
	fmt.Println(l.First().n, l.Copy().First().n)

	var k Keyed[string, *Cell]
	fmt.Println(k.Put("k", &Cell{5}).n, k.k)

	fmt.Println(whole(Small(1), 2), whole(Wide{1, 2}, Wide{3, 4}), both(Small(1), 2), through(Wide{1, 2}, Wide{5, 6}))

	var column Column[Wide]
	column.Put(Wide{7, 8})
	fmt.Println(column)

	b := lib.Box[Tag]{1}
	b.Grow(2)
	fmt.Println(b.V, lib.Sum(Tag(1), 2, 3), lib.Sum(&Cell{1}, &Cell{2}).n, lib.Pair[Tag]{1, 2}.Sum())
	fmt.Println(lib.Conv[int, Str]{3, "x"}.Do(), lib.Back[Str, int]{4, "y"}.Do(), lib.Turn(Str("z"), 5))
	fmt.Println(lib.Named[Tag]{3}.Name(), lib.Named[lib.Named[Tag]]{lib.Named[Tag]{4}}.Name(), lib.IDs[Tag]{5}.ID())
}
