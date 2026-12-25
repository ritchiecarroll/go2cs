package main

import (
	"fmt"
)

type M[T any] map[string]T

func main() {
	fmt.Printf("%T %T\n", M[[2]int]{}, [][0][2]int{})
}
