package main

import (
	"fmt"
	"se2/lib2"
)

type G[T any] struct {
	lib2.V
	X T
}

type Pub interface{ Decode() string }

var _ lib2.Sealed = &G[int]{}
var _ Pub = &G[int]{}

type O[T any] struct{ X T }

func (*O[T]) Decode() string { return "o" }

func main() {
	var a any = &G[int]{}
	_, ok := a.(lib2.Sealed)
	fmt.Println(ok)
	_, ok = a.(Pub)
	fmt.Println(ok)
	a = &O[int]{}
	_, ok = a.(Pub)
	fmt.Println(ok)
	fmt.Println(lib2.IsSealed(a))
}
