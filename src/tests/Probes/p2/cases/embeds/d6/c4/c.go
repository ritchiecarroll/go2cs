// Package c4: two foreign structs of different depth
package c4

import "example.com/probe/base"

type L struct{ base.C }

type U struct {
	base.B
	L
}

func Run() string {
	return U{base.B{base.Text("near")}, L{base.C{base.B{base.Text("far")}}}}.B.String()
}
