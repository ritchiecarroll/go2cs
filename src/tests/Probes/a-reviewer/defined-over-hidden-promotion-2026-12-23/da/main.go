// A defined type over a struct that embeds another package's struct with an unexported interface in it.
// Nothing is used: these are declarations only.
package main

import (
	"fmt"

	"dd/lib"
)

type w struct{ lib.X }

type D w

func main() { fmt.Println("da declared") }
