package main

import (
	"fmt"

	"sealg/lib"
)

type mine[T any] struct{ v T }

func (*mine[T]) sealed() {}

type box struct{ *lib.G[string] }

type vbox[T any] struct{ lib.V[T] }

func main() {
	fmt.Println(lib.IsSealed(&lib.G[int]{}), lib.IsSealed(lib.G[int]{}), lib.IsMarked(&lib.G[int]{}))
	fmt.Println(lib.IsSealed(&lib.P{}), lib.IsSealed(lib.V[int]{}), lib.IsSealed(&lib.V[int]{}))
	fmt.Println(lib.IsSealed(&mine[int]{}), lib.IsSealed(box{&lib.G[string]{}}), lib.IsSealed(vbox[int]{}), lib.IsSealed(&vbox[int]{}))
	fmt.Println(lib.Kind(&lib.G[int]{}), lib.Kind(lib.V[string]{}), lib.Kind(3))
	lib.Call(&lib.G[int]{})
	var s lib.Sealed = &lib.G[int]{}
	fmt.Println(s != nil, lib.IsSealed(s))
}
