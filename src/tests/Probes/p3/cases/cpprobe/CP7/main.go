package main

import (
	"fmt"

	"go2cs/P3CP7/lib"
)

type MyPtr *lib.Node

func local[P ~*lib.Node](p P) int { return (*p).V + lib.Use(p) }

func main() {
	n := &lib.Node{V: 7}
	fmt.Println(lib.Use(n), lib.Use(lib.NodePtr(n)), lib.Use(MyPtr(n)))
	fmt.Println(lib.Back(lib.Wrap[MyPtr](n)) == n, lib.Back(lib.Wrap[lib.NodePtr](n)) == n, lib.Wrap[*lib.Node](n) == n)
	h := lib.Holder[MyPtr]{}.Set(n)
	fmt.Println(h.Get(), lib.Holder[*lib.Node]{P: n}.Get(), local(MyPtr(n)), local(n))
}
