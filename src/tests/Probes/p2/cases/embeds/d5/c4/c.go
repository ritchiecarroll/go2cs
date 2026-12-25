// Package c4: own name, pointer
package c4

import "example.com/probe/ctx"

type Registry struct{ *ctx.Option }

func Run() string {
	r := Registry{&ctx.Option{ctx.Named("n")}}
	var i ctx.Registry = r
	return r.Name() + i.Name() + r.Option.Name()
}
