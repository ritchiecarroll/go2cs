package main

import (
	"fmt"

	"example/k436c/lib"
)

func main() {
	fmt.Println(lib.First(1), lib.Hold("s").V, *lib.Hold(2))
	fmt.Println(lib.First2(1), lib.Hold2("s").Q, lib.Last(1, 2).V, lib.Last("a").M)
	var p lib.Pair[int, string]
	p.In.X, p.In.Y = 1, "y"
	fmt.Println(p.Swapped())
	fmt.Println(p.Get(), lib.Rev[bool]("a", true).Y)
	p.In = p.Get()
	fmt.Printf("%T %v\n", lib.Rev[bool]("a", true), p)
}
