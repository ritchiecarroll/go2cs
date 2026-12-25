// Package c3: the same beside a deeper foreign one
package c3

import "example.com/probe/base"

type holds struct{ base.Text }

type S struct{ holds }

type T struct{ *S }

type U struct {
	*base.B
	T
}

func Run() string { return U{&base.B{base.Text("near")}, T{&S{holds{"far"}}}}.B.String() }
