package main

import "example.com/n1/ctx"

type Registry[T any] struct {
	ctx.Option
	V T
}

func main() { println(Registry[int]{}.V) }
