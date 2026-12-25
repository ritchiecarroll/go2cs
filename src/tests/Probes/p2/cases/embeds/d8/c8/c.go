// Package c8 is one shape.
package c8

import (
	"example.com/probe/lib"
	"fmt"
)

type wrap struct{ lib.Tri }
type S struct {
	wrap
	Tri string
}
type U struct{ *S }
type M struct{ wrap }

func (M) Tri() string { return "method" }

type other struct{ Tri }
type Tri interface{ C() string }
type c string

func (x c) C() string { return string(x) + "C" }

type Two struct {
	wrap
	other
}

func Run() string {
	s := S{wrap{lib.Impl{"s"}}, "text"}
	var i lib.Tri = s
	_, ok := any(s).(lib.Tri)
	_, okU := any(U{&s}).(lib.Tri)
	m := M{wrap{lib.Impl{"m"}}}
	t := Two{wrap{lib.Impl{"t"}}, other{c("t")}}
	var j lib.Tri = t
	var k Tri = t
	_, okT := any(t).(lib.Tri)
	_, okC := any(t).(Tri)
	f, g, h := s.A, m.B, t.C
	return fmt.Sprint(f(), g(), h(), s.A(), i.B(), ok, okU, U{&s}.A(), s.Tri, m.A(), m.Tri(), t.A(), t.C(), j.B(), k.C(), okT, okC)
}
