// The same over another package's struct that reaches an exported interface through a hidden struct.
package main

import (
	"fmt"

	"dd/lib"
)

type w struct{ lib.Box }

type D w

func main() { fmt.Println("dc declared") }
