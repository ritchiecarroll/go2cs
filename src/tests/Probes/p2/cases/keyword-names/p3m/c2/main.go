package main

import (
	"fmt"

	"example.com/probe/lib2"
)

type extra struct{ n int }

func (extra) Extra() string { return "x" }

type a struct{ lib2.NamedBig }
type b struct{ *lib2.NamedBig }
type c struct {
	*lib2.HoldsSealed
	extra
}
type e struct {
	lib2.HoldsUn
	n string
}
type f struct {
	lib2.HoldsSealer
	n string
}
type g struct {
	lib2.Sealer
	n string
}
type h struct{ lib2.Hidden }
type i struct {
	lib2.Unimplemented
	*c
}
type j struct{ lib2.NamedBoth }
type empty2 lib2.Empty
type l struct{ empty2 }

func (e e) Name() string { return e.n }
func (f f) Name() string { return f.n }
func (g g) Name() string { return g.n }

type only interface{ lib2.Sealed }

func use(name string, s only) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panics")
		}
	}()
	fmt.Print(name, " ")
	lib2.Use(s)
}

func main() {
	t := lib2.Thing{N: "t"}
	nb := lib2.NamedBig{Big: t}
	va, vb, vc := a{nb}, b{&nb}, c{&lib2.HoldsSealed{Sealed: t}, extra{}}
	use("a", va)
	use("a&", &va)
	use("b", vb)
	use("b&", &vb)
	use("c", vc)
	use("c&", &vc)
	ve := e{lib2.HoldsUn{}, "e"}
	use("e", ve)
	use("e&", &ve)
	vf, vg := f{lib2.HoldsSealer{Sealer: t}, "f"}, g{t, "g"}
	use("f", vf)
	use("f&", &vf)
	use("g", vg)
	use("g&", &vg)
	vh, vi := h{lib2.NewHidden(t)}, i{lib2.Unimplemented{}, &vc}
	use("h", vh)
	use("h&", &vh)
	use("i", vi)
	use("i&", &vi)
	vj, vl := j{lib2.NamedBoth{Both: t}}, l{empty2{Sealed: t}}
	use("j", vj)
	use("j&", &vj)
	use("l", vl)
	use("l&", &vl)
	use("zero", &c{})
	var none *a
	use("nil", none)
}
