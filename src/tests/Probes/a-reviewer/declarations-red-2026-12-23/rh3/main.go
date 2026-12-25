// Defined types over another package's struct that has a generic struct embedded. Nothing is called.
package main

import (
	"fmt"

	"rh3/lib2"
)

type Z1 lib2.X1
type Z6 lib2.X6
type Z7 lib2.X7
type Z8 lib2.X8

func main() {
	var z1 Z1
	var z6 Z6
	var z7 Z7
	var z8 Z8
	fmt.Printf("%T %T %T %T\n", z1, z6, z7, z8)
}
