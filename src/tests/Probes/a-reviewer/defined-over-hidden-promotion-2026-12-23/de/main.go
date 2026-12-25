// A defined type directly over another package's struct, and the uses that have to keep working.
package main

import (
	"fmt"

	"dd/lib"
)

type D1 lib.X

type D2 lib.B

type w struct{ lib.X }

type D3 w

func main() {
	d1 := D1(lib.NewX())
	d2 := D2(lib.NewB())
	d3 := D3(w{lib.NewX()})
	fmt.Println("de", d1.Hid(), d2.Error(), d3.Hid())
}
