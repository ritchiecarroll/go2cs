// Package c1: two depths, pointer
package c1

import (
	"fmt"

	"example.com/probe/base"
)

type S struct{ base.B }

type U struct {
	*base.B
	S
}

func Run() string {
	u := U{&base.B{base.Text("near")}, S{base.B{base.Text("far")}}}
	var s fmt.Stringer = u
	return s.String() + u.B.String() + u.S.String()
}
