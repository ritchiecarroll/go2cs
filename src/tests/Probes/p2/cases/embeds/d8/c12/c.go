// Package c12 is one shape.
package c12

import (
	"example.com/probe/lib"
	"fmt"
)

type Other = lib.Tri
type z struct{ lib.Tri }
type y struct{ z }
type x struct{ Other }
type S struct {
	y
	x
}

func Run() string {
	s := S{y{z{lib.Impl{"deep"}}}, x{lib.Impl{"near"}}}
	var i lib.Tri = s
	_, ok := any(s).(lib.Tri)
	f := s.A
	return fmt.Sprint(f(), s.A(), i.B(), ok)
}
