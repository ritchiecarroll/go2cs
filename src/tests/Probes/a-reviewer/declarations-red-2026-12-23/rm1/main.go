// Defined types over another package's struct whose method comes from deeper embeds. Nothing is called.
package main

import (
	"fmt"

	"rm1/lib"
)

type Z1 lib.Y1
type Z2 lib.Y2
type Z3 lib.Y3
type Z4 lib.Y4
type Z5 lib.Y5
type Z6 lib.Y6

func main() {
	var z1 Z1
	var z2 Z2
	var z3 Z3
	var z4 Z4
	var z5 Z5
	var z6 Z6
	fmt.Printf("%T %T %T %T %T %T\n", z1, z2, z3, z4, z5, z6)
}
