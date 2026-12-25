// Defined types over another package's struct whose promoted method lies in a third package. Each method is called.
package main

import (
	"fmt"

	"rn2/lib"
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
	var z1 Z1
	var z2 Z2
	var z4 Z4
	var z6 Z6
	var z7 Z7
	var z9 Z9
	var z9g Z9g[string]
	var z10 Z10
	var z11 Z11
	var z12 Z12
	fmt.Println("01", z1.Pair())
	fmt.Println("02", z2.Pair())
	fmt.Println("04", z4.Pair())
	fmt.Println("06", z6.Pair())
	fmt.Println("07", z7.Pair())
	fmt.Println("09", z9.Pair(), z9g.Pair())
	fmt.Println("10", z10.Pair())
	fmt.Println("11", z11.Plain())
	fmt.Println("12", z12.Plain())
	var p interface{ Pair() string } = z10
	var q interface{ Plain() string } = z12
	fmt.Println("13", p.Pair(), q.Plain())
	f, g := z6.Pair, Z2.Pair
	fmt.Println("14", f(), g(z2))
}
