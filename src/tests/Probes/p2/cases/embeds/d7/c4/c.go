// Package c4: another method of the name further down.
package c4

import (
	"fmt"

	"example.com/probe/base"
)

type s1 struct{ base.Text }

type s2 struct{ s1 }

type S struct{ s2 }

type U struct {
	base.B
	S
}

func Run() string {
	var s fmt.Stringer = U{base.B{base.Text("near")}, S{s2{s1{"far"}}}}
	return s.String()
}
