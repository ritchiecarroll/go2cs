// Package c7: own name, generic, pointer to the other package
package c7

import "example.com/probe/ctx"

type Registry[T any] struct {
	*ctx.Option
	V T
}

func Run() string {
	r := Registry[int]{&ctx.Option{ctx.Named("n")}, 1}
	var i ctx.Registry = r
	return r.Name() + i.Name() + r.Option.Name()
}
