// Package c3: two depths, both of the other package
package c3

import (
	"fmt"

	"example.com/probe/base"
)

type U struct {
	*base.C
	base.B
}

func Run() string {
	u := U{&base.C{base.B{base.Text("far")}}, base.B{base.Text("near")}}
	var s fmt.Stringer = u
	return s.String() + u.B.String() + u.C.String()
}
