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
	return r.registry.Name()
}
