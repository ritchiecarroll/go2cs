package main

import "example.com/n3/ctx"

type Registry struct {
	*ctx.Option
	V int
}
type mid struct{ ctx.Option }
type Other struct{ mid }

func main() { println(Registry{}.V, Other{}.Registry == nil) }
