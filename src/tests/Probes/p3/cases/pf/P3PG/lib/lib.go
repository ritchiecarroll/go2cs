package lib

type GArgs[T any] struct {
	Val  T
	Name string
}

func (g GArgs[T]) Get() T { return g.Val }

type GMid[T any] struct{ GArgs[T] }

type GFar[T any] struct{ GMid[T] }

type GPFar[T any] struct{ *GMid[T] }

type Pair[K comparable, V any] struct {
	Key K
	GFar[V]
}
