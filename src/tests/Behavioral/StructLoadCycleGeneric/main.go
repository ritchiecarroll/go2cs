// A struct that reaches itself by value through another struct and a generic type: .NET loads no such type, so the field is stored as
// the same generic type over a type outside the cycle, and read as what it is.
package main

import "fmt"

type Wrap[T any] struct {
	n     int
	items []T
	last  *T
}

func (w *Wrap[T]) Add(t T) { w.items = append(w.items, t); w.n++; w.last = &w.items[len(w.items)-1] }
func (w Wrap[T]) Len() int { return len(w.items) }

type A struct {
	b B
	v int
}
type B struct {
	kids Wrap[A]
	List List[A]
	s    string
}
type List[T any] []T

func (l List[T]) Count() int { return len(l) }

func main() {
	tree()
	shapes()
	constraints()
	packages()
	blanks()
	kept()
}

func tree() {
	a := A{v: 1}
	a.b.kids.Add(A{v: 2})
	a.b.kids.Add(A{v: 3})
	a.b.kids.items[0].v = 9
	a.b.kids.items = append(a.b.kids.items, A{v: 4})
	c := a
	c.b.kids.n = 77
	c.b.List = append(c.b.List, a, c)
	c.b.List[0].b.kids.Add(A{v: 5})
	p := &c.b.kids
	p.n++
	q := &a.b
	q.kids.n += 5
	fmt.Println(a.b.kids.n, c.b.kids.n, a.b.kids.Len(), c.b.kids.items[2].v, c.b.List.Count(), len(c.b.List[0].b.kids.items), a.b.kids.last.v)
	w := a.b.kids
	w.n = 0
	fmt.Println(a.b.kids.n, w.n, B{kids: Wrap[A]{n: 3}}.kids.n, len(A{}.b.List))
	f := a.b.kids.Add
	f(A{v: 6})
	fmt.Printf("%v %+v\n", a.b.kids.items[3], B{s: "x"})
	fmt.Printf("%T %T\n", a.b.kids, c.b.List)
}
