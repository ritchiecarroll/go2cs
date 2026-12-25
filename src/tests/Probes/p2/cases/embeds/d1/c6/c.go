// Package c6: a method of the deep interface has a result this package cannot name.
package c6

import "example.com/probe/libo"

type S struct{ libo.Box }

type T struct{ libo.Box }

func (T) Label() string { return "own label" }

func Run() string {
	s := S{libo.NewBox()}
	t := T{libo.NewBox()}
	var o libo.Opaque = s
	var q libo.Opaque = t
	_ = q.State()
	return o.Label() + q.Label()
}
