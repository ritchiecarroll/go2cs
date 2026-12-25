// Package c16 is one shape.
package c16

import (
	"example.com/probe/lib"
	"fmt"
)

type Tri struct{ lib.Tri }

func Run() string {
	type local struct{ Tri }
	l := local{Tri{lib.Impl{"l"}}}
	a := struct {
		Tri
		N int
	}{Tri{lib.Impl{"a"}}, 1}
	var i lib.Tri = l
	var j lib.Tri = a
	_, ok := any(l).(lib.Tri)
	f, g := l.A, a.B
	return fmt.Sprint(f(), g(), l.A(), a.B(), i.A(), j.A(), ok)
}
