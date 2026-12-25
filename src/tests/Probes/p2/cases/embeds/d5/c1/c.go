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
	return u.String() + Use() + u.B.String() + u.S.String()
}

func Use() string {
	var u any = U{}
	_, ok := u.(interface{ String() string })
	return fmt.Sprint(ok)
}
