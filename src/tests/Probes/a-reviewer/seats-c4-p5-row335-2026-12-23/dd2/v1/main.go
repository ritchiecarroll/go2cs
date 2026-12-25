// A pointer embed of the other package's struct.
package main

import (
	"fmt"

	"dd2/lib"
)

type w struct{ *lib.X }

type D w

func main() { fmt.Println("v1 declared") }
