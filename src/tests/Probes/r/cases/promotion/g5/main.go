package main

import (
	"fmt"

	"g5/lib2"
)

type G1[T any] struct {
	lib2.A1
	v T
}
type G2[T any] struct {
	*lib2.P
	v T
}
type G3[T any] struct {
	lib2.P
	v T
}

func main() {
	fmt.Println(lib2.Try(G1[int]{}), lib2.Try(&G1[int]{}))
	fmt.Println(lib2.Try(G2[int]{P: &lib2.P{}}), lib2.Try(&G2[int]{P: &lib2.P{}}))
	fmt.Println(lib2.Try(G3[int]{}), lib2.Try(&G3[int]{}))
	fmt.Println(lib2.Try(G1[string]{}), lib2.Try(&G1[string]{}))
}
