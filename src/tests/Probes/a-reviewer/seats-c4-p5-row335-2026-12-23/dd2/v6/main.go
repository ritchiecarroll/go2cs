// Both hidden interfaces side by side, and the struct's own method beside them.
package main

import (
	"fmt"

	"dd2/lib"
)

type w struct {
	lib.X
	lib.B
}

func (w) Own() string { return "own" }

type D w

func main() { fmt.Println("v6 declared") }
