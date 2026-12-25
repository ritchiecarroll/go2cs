// Package c12: the struct between has the interface's name.
package c12

import "example.com/probe/lib"

type Pair struct{ lib.Pair }

type S struct{ Pair }

type T struct{ *Pair }

func (T) First() string { return "own first" }

func Run() string {
	s := S{Pair{lib.Impl{"a"}}}
	t := T{&Pair{lib.Impl{"b"}}}
	var p lib.Pair = s
	var q lib.Pair = t
	return p.First() + s.Second() + q.First() + q.Second() + t.Second()
}
