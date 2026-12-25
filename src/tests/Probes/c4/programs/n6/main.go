package main

import "example.com/n6/ctx"

type mid struct{ ctx.Option }
type Other struct{ mid }

func main() { println(Other{}.Registry == nil) }
