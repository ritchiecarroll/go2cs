package al

import "example/q7/lib"

type Val = lib.Val

type base struct{ Val }

type Wrap struct {
	*base
	N int
}

func New(v Val, n int) *Wrap { return &Wrap{&base{v}, n} }
