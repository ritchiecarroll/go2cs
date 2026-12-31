package main

import (
	"fmt"

	"FixedTypeAsGenericInterface/lib"
)

// A literal nil as the argument of a method whose parameter is the type parameter of an interface constrained by itself. The
// parameter is a class of its own in C#, which golib's nil does not convert to (CS1503).

type R struct{ n int }

func (r *R) Same(o *R) bool { return r == o }

type J[T J[T]] interface{ Same(T) bool }

type U struct{ n int }

func (u *U) Same(o *U) bool { return u == o }

// Tree calls the method through its type parameter.
type Tree[T I[T]] struct{ last T }

func (t *Tree[T]) Put(v T) bool { t.last = v; return v.Same(v) }

func selfConstrained() {
	r := &R{}
	var j J[*R] = r
	fmt.Println(j.Same(nil), j.Same(r), j.Same((*R)(nil)), (j.Same)(nil))
	var w lib.I[*lib.W] = &lib.W{}
	fmt.Println(w.Same(nil))
	u := &U{}
	var t Tree[*U]
	fmt.Println(t.Put(nil), t.last == nil, t.Put(u), t.last == u)
	var i I[*U] = u
	f := i.Same
	fmt.Println(i.Same(nil), f(nil), f(u))
}
