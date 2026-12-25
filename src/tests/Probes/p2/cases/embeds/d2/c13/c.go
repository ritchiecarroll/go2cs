// Package c13: the deep field is unexported in another package, its type is exported.
package c13

import (
	"example.com/probe/libl"
)

type S struct{ libl.Lower }

type T struct{ libl.Lower }

func (T) First() string { return "own first" }

func Run() string {
	s := S{libl.NewLower()}
	t := T{libl.NewLower()}
	return s.Lower.First() + t.First() + t.Lower.Second()
}
