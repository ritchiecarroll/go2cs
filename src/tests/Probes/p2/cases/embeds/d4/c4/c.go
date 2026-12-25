// Package c4: own name, pointer
package c4

import "example.com/probe/ctx"

type Registry struct{ *ctx.Option }

func Run() string {
	r := Registry{&ctx.Option{ctx.Named("n")}}
	return r.Option.Name()
}
