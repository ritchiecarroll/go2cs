// Package c8: own name, own package below, value and pointer
package c8

import "example.com/probe/ctx"

type inner struct{ ctx.Registry }

type Registry struct{ inner }

func Run() string {
	r := Registry{inner{ctx.Named("n")}}
	var i ctx.Registry = r
	return r.Name() + i.Name() + r.inner.Name()
}
