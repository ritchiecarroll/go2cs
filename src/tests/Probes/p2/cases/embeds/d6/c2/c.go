// Package c2: another method of the name three levels down
package c2

import "example.com/probe/base"

type text string

func (t text) String() string { return string(t) }

type s1 struct{ text }

type s2 struct{ s1 }

type S struct{ s2 }

type U struct {
	base.B
	S
}

func Run() string { return U{base.B{base.Text("near")}, S{s2{s1{"far"}}}}.B.String() }
