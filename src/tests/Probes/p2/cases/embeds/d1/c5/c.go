// Package c5: the deep interface is generic over a type this package cannot name.
package c5

import "example.com/probe/libh"

type S struct{ libh.Holds }

type T struct {
	libh.Holds
	n int
}

func (T) Name() string { return "own name" }

func Run() string {
	s := S{libh.NewHolds()}
	t := T{libh.NewHolds(), 1}
	_ = t.Get()
	return s.Name() + t.Name()
}
