// Package c7: own name, generic, pointer to the other package
package c7

import "example.com/probe/ctx"

type Registry[T any] struct {
	*ctx.Option
	V T
}

func Run() string {
	r := Registry[int]{&ctx.Option{ctx.Named("n")}, 1}
	return r.Option.Name()
}
