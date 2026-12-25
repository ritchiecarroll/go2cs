// Package c5: own name, value
package c5

import "example.com/probe/ctx"

type Registry struct{ ctx.Option }

func Run() string {
	r := Registry{ctx.Option{ctx.Named("n")}}
	var i ctx.Registry = r
	return r.Name() + i.Name() + r.Option.Name()
}
