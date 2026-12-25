// Package lib2 has a generic struct with a method, a struct that embeds a pointer to it, and a plain struct with one.
package lib2

type G[X any] struct{ val X }

func (g G[X]) Pair() string { return "G.Pair" }

type Over struct{ *G[string] }

type Plain struct{}

func (Plain) Pair() string { return "Plain.Pair" }
