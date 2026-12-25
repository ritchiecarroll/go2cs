// Package c5: a field of the method name further down
package c5

import "example.com/probe/base"

type s1 struct{ String string }

type s2 struct{ s1 }

type S struct{ s2 }

type U struct {
	base.B
	S
}

func Run() string { return U{base.B{base.Text("near")}, S{s2{s1{"far"}}}}.B.String() }
