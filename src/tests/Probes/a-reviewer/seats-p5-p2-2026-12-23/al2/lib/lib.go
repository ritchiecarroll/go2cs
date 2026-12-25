// Package lib embeds its own interface through an alias of another name.
package lib

type Named interface{ N() int }

type Own = Named

type impl struct{ n int }

func (i impl) N() int { return i.n }

type X struct{ Own }

func New(n int) *X { return &X{impl{n}} }

func Call(a Named) int { return 10 * a.N() }
