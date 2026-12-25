// Package c17 is one shape.
package c17

import (
	"example.com/probe/lib"
	"fmt"
)

type Tri struct{ lib.Tri }
type half struct{ s string }

func (h half) A() string { return "half" + h.s }

type Doc struct {
	Tri
	near
}
type near struct{ s string }
type T struct {
	*Tri
	half
}
type Shadow struct{ Tri }

func (Shadow) B() string { return "shadow" }

type nilDoc struct{ *Tri }

func Run() (s string) {
	d := Doc{Tri{lib.Impl{"d"}}, near{"x"}}
	w := Shadow{Tri{lib.Impl{"w"}}}
	var i lib.Tri = w
	f, g := d.B, w.A
	s = fmt.Sprint(f(), g(), d.A(), d.s, w.A(), w.B(), i.A(), i.B())
	defer func() { s += fmt.Sprint(recover() != nil) }()
	var n nilDoc
	return n.A()
}
