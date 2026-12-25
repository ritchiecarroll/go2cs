// Package c6: own name, generic, own package below
package c6

import "example.com/probe/ctx"

type registry struct{ ctx.Registry }

type Registry[T any] struct {
	registry
	V T
}

func Run() string {
	r := Registry[int]{registry{ctx.Named("n")}, 1}
	var i ctx.Registry = r
	return r.Name() + i.Name() + r.registry.Name()
}
