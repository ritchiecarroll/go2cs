// Package c2: two deep fields of one name, with different methods.
package c2

import "example.com/probe/lib"

type Pair interface{ Third() string }

type third struct{}

func (third) Third() string { return "third" }

type a struct{ lib.Pair }

type b struct{ Pair }

type S struct {
	a
	b
}

func Run() string {
	s := S{a{lib.Impl{"a"}}, b{third{}}}
	var p lib.Pair = s
	var q Pair = s
	return p.First() + q.Third() + s.Second()
}
