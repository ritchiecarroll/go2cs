package main

import "example.com/n5/ctx"

type Registry struct{ *ctx.Option }

func main() { println(Registry{}.Option == nil) }
