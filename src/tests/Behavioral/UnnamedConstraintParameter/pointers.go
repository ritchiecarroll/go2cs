// The same constraints with pointers, which the constraint proxy refused: no one proxy class can stand for every U.
package main

import (
	"fmt"

	"UnnamedConstraintParameter/lib"
)

type item struct{ s string }

func (i *item) Name() string {
	if i == nil {
		return "nil item"
	}
	i.s += "."
	return "item" + i.s
}

type outer struct {
	*item
	n int
}
type box[E any] struct{ e E }

func (b *box[E]) Name() string { return fmt.Sprintf("box %T", b.e) }

type val struct{ n int }

func (v val) Name() string { return fmt.Sprint("val ", v.n) }

func Names[T Marker[U], U any](u U, ts ...T) (s string) {
	for _, t := range ts {
		s += t.Name() + ";"
	}
	return
}
func First[T Marker[U], U any](u U, ts []T) T { return ts[0] }
func Identity[T Marker[U], U any](t T, u U) string {
	var m Marker[U] = t
	_, isItem := any(t).(*item)
	_, other := any(t).(Marker[bool])
	f := t.Name
	return m.Name() + fmt.Sprint(isItem, other) + f()
}

type Reg[T Marker[U], U comparable] struct{ m map[U]T }

func (r *Reg[T, U]) Put(u U, t T) { r.m[u] = t }
func (r *Reg[T, U]) Get(u U) (T, bool) {
	t, ok := r.m[u]
	return t, ok
}

func pointers() {
	i := &item{"x"}
	b := &box[int]{1}
	v := &val{7}
	o := &outer{i, 2}
	fmt.Println(Pass(i, 1), Pass(i, "s"), i.s)
	fmt.Println(Pass(b, 1), Pass(b, "s"))
	fmt.Println(NameOf(v, 1), NameOf(v, "s"), NameOf(*v, "s"), NameOf(o, 1), NameOf(*o, "s"), i.s)
	fmt.Println(Names("u", i, i), Names(1, b), Names[*item]("u", nil), i.s)
	fmt.Println(First("s", []*item{i}) == i, First(1, []*box[int]{b}) == b)
	fmt.Println(Identity(i, 1), Identity(b, "s"), i.s)
	r := &Reg[*item, string]{map[string]*item{}}
	r.Put("a", i)
	g, ok := r.Get("a")
	z, no := r.Get("z")
	fmt.Println(g == i, ok, z == nil, no)
	fmt.Println(lib.New(i, 1).Say(), lib.New(b, "s").Say(), lib.New(i, "s").T == i)
	fmt.Printf("%T %T\n", r, lib.New(b, "s"))
	fmt.Println(lib.NameOf(&lib.Box[int]{1}, "s"), NameOf(&lib.Box[int]{1}, "s"))
	h := NameOf[*item, string]
	fmt.Println(h(i, "s"), i.s)
	func() {
		defer func() { fmt.Println("recovered", recover() != nil) }()
		var np *val
		fmt.Println(NameOf(np, 1))
	}()
}
