// Package lib embeds an unnamed interface through an alias.
package lib

type Anon = interface{ N() int }

type impl struct{ n int }

func (i impl) N() int { return i.n }

type X struct{ Anon }

func New(n int) X { return X{impl{n}} }

func Call(a Anon) int { return 10 * a.N() }
