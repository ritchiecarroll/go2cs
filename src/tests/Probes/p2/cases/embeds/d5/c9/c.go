// Package c9: own name, by pointer to an own struct
package c9

import "example.com/probe/ctx"

type inner struct{ ctx.Registry }

type Registry struct{ *inner }

func Run() string {
	r := Registry{&inner{ctx.Named("n")}}
	var i ctx.Registry = r
	return r.Name() + i.Name() + r.inner.Name()
}
