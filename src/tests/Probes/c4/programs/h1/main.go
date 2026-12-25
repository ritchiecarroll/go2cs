package main

import "example.com/h1/base"

type S struct{ base.B }

func main() { println(S{}.B == base.B{}) }
