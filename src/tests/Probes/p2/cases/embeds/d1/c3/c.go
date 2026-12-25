// Package c3: a method of the struct has the deep field's name.
package c3

import "example.com/probe/lib"

type wrap struct{ lib.Pair }

type S struct{ wrap }

func (S) Pair() string { return "method" }

type T struct{ wrap }

func (T) Pair() string  { return "method" }
func (T) First() string { return "own first" }

func Run() string {
	s := S{wrap{lib.Impl{"a"}}}
	t := T{wrap{lib.Impl{"b"}}}
	var p lib.Pair = s
	var q lib.Pair = t
	return p.First() + q.Second() + s.Pair() + t.Pair()
}
