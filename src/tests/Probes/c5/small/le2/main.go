package main

import (
	"fmt"
	"le2/lib"
)

type deep struct{ lib.V }

type mine struct{}

func (mine) Kind() string { return "mine" }

type W struct {
	deep
	mine
}

type G[T any] struct {
	lib.V
	t T
}

func main() {
	fmt.Println(lib.IsSealed(W{}), W{}.Kind())
	fmt.Println(lib.IsSealed(G[int]{}), lib.IsSealed(&G[int]{}))
}
