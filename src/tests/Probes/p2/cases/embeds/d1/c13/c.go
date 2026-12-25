// Package c13: the deep field is unexported in another package, its type is exported.
package c13

import (
	"example.com/probe/lib"
	"example.com/probe/libl"
)

type S struct{ libl.Lower }

type T struct{ libl.Lower }

func (T) First() string { return "own first" }

func Run() string {
	s := S{libl.NewLower()}
	t := T{libl.NewLower()}
	var p lib.Pair = s
	var q lib.Pair = t
	return p.First() + s.Second() + q.First() + t.Second()
}
