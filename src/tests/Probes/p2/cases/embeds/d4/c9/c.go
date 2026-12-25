// Package c9: own name, by pointer to an own struct
package c9

import "example.com/probe/ctx"

type inner struct{ ctx.Registry }

type Registry struct{ *inner }

func Run() string {
	r := Registry{&inner{ctx.Named("n")}}
	return r.inner.Name()
}
