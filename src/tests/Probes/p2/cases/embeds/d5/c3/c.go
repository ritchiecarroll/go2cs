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
	return u.String() + Use() + u.B.String() + u.C.String()
}

func Use() string {
	var u any = U{}
	_, ok := u.(interface{ String() string })
	return fmt.Sprint(ok)
}
