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
	return s.Pair.First() + t.First() + t.Pair.Second()
}
