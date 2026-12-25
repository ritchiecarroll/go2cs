package main

import (
	"fmt"
	"ljn/lib"
)

type W struct{ lib.V }

type G[T any] struct {
	lib.V
	t T
}

func main() {
	fmt.Println(lib.IsSealed(W{}), lib.IsSealed(&W{}), lib.IsSealed(G[int]{}), lib.IsSealed(&G[int]{}))
}
