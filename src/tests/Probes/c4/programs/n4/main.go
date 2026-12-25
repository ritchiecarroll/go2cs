package main

import "example.com/n4/ctx"

type Reg[T any] struct {
	ctx.Option
	V T
}

func main() { println(Reg[int]{}.V) }
