package main

import "example.com/o2/lib"

type S struct{ lib.Base }

func main() { println(S{}.Adapter == nil) }
