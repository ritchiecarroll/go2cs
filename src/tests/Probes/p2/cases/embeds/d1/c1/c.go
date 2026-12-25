// Package c1: the deep field's name is taken by a field of the struct, the methods are not.
package c1

import "example.com/probe/lib"

type wrap struct{ lib.Pair }

type S struct {
	wrap
	Pair string
}

type T struct {
	wrap
	Pair string
}

func (T) First() string { return "own first" }

func Run() string {
	s := S{wrap{lib.Impl{"a"}}, "text"}
	t := T{wrap{lib.Impl{"b"}}, "text"}
	var p lib.Pair = s
	var q lib.Pair = t
	return p.First() + p.Second() + q.First() + q.Second() + t.Second() + s.Pair
}
