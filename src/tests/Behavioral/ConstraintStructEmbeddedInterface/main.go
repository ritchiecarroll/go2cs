// ConstraintStructEmbeddedInterface: a type argument that is a pointer to a struct which embeds an INTERFACE.
// Go promotes the interface's methods to the pointer, so `*tagged` satisfies the constraint without a method of its
// own. The constraint proxy forwards each member to the embedded interface value: the pointer has no such method in
// C#. The value is read at each call, so a new one put in the field is seen, and a nil one panics as in Go.
package main

import (
	"fmt"

	"go2cs/ConstraintStructEmbeddedInterface/lib"
)

type embI struct{ lib.Namer }

type embS struct {
	lib.Setter
	n int
}

type deep struct{ embS }

type deepPtr struct{ *embS }

type over struct {
	lib.Setter
	hits int
}

func (o *over) Name() string { o.hits++; return "over " + o.Setter.Name() }

type two struct {
	embI
	fmt.Stringer
}

type gen[T any] struct {
	lib.Setter
	v T
}

type str string

func (s str) String() string { return string(s) }

func show[T lib.Namer](x T) string { return "(" + x.Name() + ")" }

func put[T lib.Setter](x T, s string) string { n := x.Set(s); return fmt.Sprint(x.Name(), n) }

func text[T fmt.Stringer](x T) string { return x.String() }

func first[T lib.Namer](xs []T) T { return xs[0] }

func grow[T lib.Namer](xs []T, x T) []T { fmt.Println(x.Name()); return append(xs, x) }

func try(f func() string) (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = fmt.Sprint("panic: ", r)
		}
	}()
	return f()
}

func main() {
	i := &lib.Item{N: "a"}
	fmt.Println(show(&embI{i}), show(&embS{i, 1}), show(&deep{embS{i, 1}}), show(&deepPtr{&embS{i, 1}}))
	fmt.Println(put(&embS{i, 1}, "b"), put(&deep{embS{i, 1}}, "c"), put(&deepPtr{&embS{i, 1}}, "dd"), i.N)
	o := &over{Setter: i}
	fmt.Println(show(o), put(o, "eee"), o.hits)
	fmt.Println(show(&two{embI{i}, str("s")}), text(&two{embI{i}, str("s")}))
	fmt.Println(show(&gen[int]{i, 3}), put(&gen[string]{i, "x"}, "f"))
	fmt.Println(lib.Show(&embI{i}), lib.Put(&embS{i, 1}, "g"), lib.Show(&gen[int]{i, 3}), lib.Show(&deep{embS{i, 1}}))
	fmt.Println(show(&lib.Named{Namer: i}), show(&lib.Deep{Named: lib.Named{Namer: i}}), show(&lib.Ptr{Named: &lib.Named{Namer: i}}), put(&lib.Box[int]{Setter: i}, "h"))
	fmt.Println(lib.Show(&lib.Named{Namer: i}), lib.Show(&lib.Box[int]{Setter: i}))
	fmt.Println(first([]*embI{{i}}).Name(), len(grow([]*embS{}, &embS{i, 2})))
	fmt.Println((&lib.Shelf[*embI]{}).Add(&embI{i}).Names(), (&lib.Shelf[*lib.Named]{}).Add(&lib.Named{Namer: i}).Names())
	e := &embI{i}
	f := show[*embI]
	fmt.Println(f(e))
	e.Namer = &lib.Item{N: "changed"}
	fmt.Println(f(e))
	fmt.Println(try(func() string { return show(&embI{}) }))
	fmt.Println(try(func() string { return show[*embI](nil) }))
	witnesses()
	pairs()
}
