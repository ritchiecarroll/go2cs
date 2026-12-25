// Package c2: a generic struct over a struct that embeds an interface.
package c2

import "example.com/probe/base"

type wrap struct{ base.Pair }

type S[T any] struct {
	wrap
	v T
}

type P[T any] struct {
	*wrap
	v T
}

func (p *P[T]) First() string { return "own first" }

func Run() string {
	s := S[int]{wrap{base.Impl{"s"}}, 1}
	p := &P[string]{&wrap{base.Impl{"p"}}, "v"}
	return s.wrap.First() + p.First() + p.v
}
