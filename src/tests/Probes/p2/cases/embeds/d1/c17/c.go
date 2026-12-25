// Package c17: types of a function.
package c17

import "example.com/probe/lib"

func Run() string {
	type wrap struct{ lib.Pair }
	type outer struct {
		wrap
		n int
	}
	type speaker interface{ First() string }
	type holds struct{ speaker }
	type far struct {
		holds
		lib.Impl
	}
	o := outer{wrap{lib.Impl{"a"}}, 1}
	f := far{holds{lib.Impl{"b"}}, lib.Impl{"c"}}
	var p lib.Pair = o
	return p.First() + o.Second() + f.First() + f.Second()
}
