package main

import (
	"fmt"
	"li3/lib"
)

type G[T any] struct {
	lib.V
	t T
}

type H[T any] struct{ lib.V }

type E[T any] struct {
	*lib.V
	t T
}

func main() {
	fmt.Println(lib.IsSealed(&G[int]{}), lib.IsSealed(&H[int]{}), lib.IsSealed(&E[int]{V: &lib.V{}}))
	var v any = &G[string]{}
	_, ok := v.(lib.Sealed)
	fmt.Println(ok)
}
