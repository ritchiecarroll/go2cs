// Defined types over another package's struct whose promoted method lies in a third package. Nothing is called.
package main

import (
	"fmt"

	"rn1/lib"
)

type Z1 lib.Y1
type Z2 lib.Y2
type Z3 lib.Y3
type Z4 lib.Y4
type Z5 lib.Y5
type Z6 lib.Y6
type Z7 lib.Y7
type Z8 lib.Y8
type Z9 lib.Y9[int]
type Z9g[T any] lib.Y9[T]
type Z10 lib.Y10
type Z11 lib.Y11
type Z12 lib.Y12

func main() {
	fmt.Printf("%T %T %T %T %T %T %T\n", Z1{}, Z2{}, Z3{}, Z4{}, Z5{}, Z6{}, Z7{})
	fmt.Printf("%T %T %T %T %T %T\n", Z8{}, Z9{}, Z9g[string]{}, Z10{}, Z11{}, Z12{})
}
