// Two levels of the other package's structs.
package main

import (
	"fmt"

	"dd2/lib"
)

type w struct{ lib.Y }

type D w

func main() { fmt.Println("v3 declared") }
