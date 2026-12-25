// The same over another package's struct that embeds the predeclared error.
package main

import (
	"fmt"

	"dd/lib"
)

type w struct{ lib.B }

type D w

func main() { fmt.Println("db declared") }
