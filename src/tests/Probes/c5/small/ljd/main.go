package main

import (
	"fmt"
	"ljd/lib"
)

type G[T any] struct {
	lib.V
	t T
}

func main() {
	p := &G[int]{t: 1}
	fmt.Println(lib.IsSealed(p), lib.IsSealed(*p))
	var s lib.Sealed = &G[string]{}
	fmt.Println(s.Kind(), lib.IsSealed(p))
}
