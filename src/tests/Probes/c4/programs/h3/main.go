package main

import "example.com/h3/base"

type S struct{ base.B }

func main() { println(S{}.B == base.B{}) }
