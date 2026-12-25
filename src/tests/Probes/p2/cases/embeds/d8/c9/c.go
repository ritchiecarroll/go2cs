// Package c9 is one shape.
package c9

import (
	"example.com/probe/lib"
	"fmt"
)

type S13 struct {
	Tri int
	*lib.Direct
}

func (S13) A() string { return "own" }

type V13 struct {
	Tri int
	lib.Direct
}

func Run() string {
	d := lib.Direct{lib.Impl{"d"}}
	s := S13{1, &d}
	v := V13{2, d}
	var i lib.Tri = s
	var j lib.Tri = v
	_, ok := any(s).(lib.Tri)
	_, okV := any(&v).(lib.Tri)
	f, g := s.B, v.B
	return fmt.Sprint(f(), g(), s.A(), s.B(), v.A(), v.B(), i.B(), j.A(), ok, okV)
}
