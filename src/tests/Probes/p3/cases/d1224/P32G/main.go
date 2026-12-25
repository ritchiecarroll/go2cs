package main

import (
	"fmt"

	"P32G/lib"
)

type gen[T any] struct {
	lib.Gate
	v T
}

func main() {
	g := gen[int]{lib.Door{N: "d"}, 1}
	fmt.Println(lib.Use(g), "|", lib.Use(&g))
}
