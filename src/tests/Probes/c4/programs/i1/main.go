package main

import "example.com/i1/base"

type S struct{ base.A }
type M struct{ base.M }
type G struct{ base.G[int] }
type GG[T any] struct{ *base.G[T] }
type T struct{ base.Two }
type U struct {
	base.Two
	error
}

func main() {
	println(S{}.A == base.A{}, M{}.M == base.M{}, G{}.V, GG[int]{}.G == nil, T{}.Stringer == nil, U{}.error == nil)
}
