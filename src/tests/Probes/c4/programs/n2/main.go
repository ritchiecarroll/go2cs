package main

import "example.com/n2/ctx"

type Registry struct {
	ctx.Option
	V int
}

func main() { println(Registry{}.V) }
