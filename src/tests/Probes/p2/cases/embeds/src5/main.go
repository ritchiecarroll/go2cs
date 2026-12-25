package main

import (
	"fmt"

	"example.com/probe/lib"
)

type x4[T any] struct {
	N int
	lib.DB[T]
}

func main() {
	w := x4[string]{1, lib.DB[string]{Val: "w"}}
	z := w
	z.DB.Val += "1"
	fmt.Println(w.N, w.DB.Val, z.DB.Val)
}
