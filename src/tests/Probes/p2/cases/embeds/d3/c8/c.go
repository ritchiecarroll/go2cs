// Package c8: local types and an anonymous struct.
package c8

import "example.com/probe/base"

type wrap struct{ base.Pair }

type field struct {
	in struct {
		wrap
		n int
	}
}

func generic[T any](v T) string {
	type holder struct{ base.Pair }
	type outer struct {
		holder
		v T
	}
	o := outer{holder{base.Impl{"g"}}, v}
	return o.holder.First()
}

func Run() string {
	var f field
	f.in.wrap = wrap{base.Impl{"f"}}
	x := struct {
		*wrap
		n int
	}{&f.in.wrap, 1}
	return f.in.wrap.First() + x.wrap.Second() + generic(3)
}
