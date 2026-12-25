// Two levels of this package's own structs above it.
package main

import (
	"fmt"

	"dd2/lib"
)

type m struct{ lib.X }

type w struct{ m }

type D w

func main() { fmt.Println("v2 declared") }
