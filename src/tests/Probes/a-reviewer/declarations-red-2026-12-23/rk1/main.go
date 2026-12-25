// Structs that embed another package's defined type over a struct with an embedded interface. Nothing is called.
package main

import (
	"fmt"

	"rk1/lib2"
)

type Y1[X any] struct { // a generic struct over the alias of the unexported defined type
	lib2.Open
	val X
}

type Y2 struct{ lib2.Open } // a plain struct over it

type Y3[X any] struct { // a generic struct over an exported defined type
	lib2.Shown
	val X
}

type Y4[X any] struct { // a generic struct over the struct itself
	lib2.Base
	val X
}

func main() {
	var y1 Y1[int]
	var y2 Y2
	var y3 Y3[int]
	var y4 Y4[int]
	fmt.Printf("%T %T %T %T\n", y1, y2, y3, y4)
}
