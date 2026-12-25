package main

import "e3s/p"

type T struct{ p.Base }

func (T) do() {}

func main() { _, ok := any(T{}).(p.Doer); println(ok) }
