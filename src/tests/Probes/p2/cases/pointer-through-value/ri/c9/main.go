package main

import (
	"fmt"

	"example.com/probe/lib"
)

type own[T any] struct {
	lib.Two
	v T
}

func main() {
	o := &own[int]{Two: lib.New("a")}
	fmt.Println(lib.Set(o, "b"), lib.F(o))
}
