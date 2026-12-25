package main

import "e4s/p"

type T struct{ p.Base }

func (T) do() {}

func main() { var d p.Doer = T{}; println(d != nil) }
