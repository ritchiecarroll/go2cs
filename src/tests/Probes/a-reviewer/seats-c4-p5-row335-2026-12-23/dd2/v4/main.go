// A generic struct as the base.
package main

import (
	"fmt"

	"dd2/lib"
)

type w[T any] struct {
	lib.X
	v T
}

type D w[int]

type G[T any] w[T]

func main() { fmt.Println("v4 declared") }
