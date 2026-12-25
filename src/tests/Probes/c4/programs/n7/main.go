package main

import "example.com/n7/ctx"

type Registry struct{ V int }
type mid struct{ ctx.Option }
type Other struct{ mid }

func main() { println(Other{}.Registry == nil) }
