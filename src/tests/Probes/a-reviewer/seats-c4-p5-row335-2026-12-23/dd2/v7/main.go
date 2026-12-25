// The interface below an unexported struct of the other package; the other package's own defined type.
package main

import (
	"fmt"

	"dd2/lib"
)

type w struct{ lib.Z }

type D w

type w2 struct{ lib.DX }

type D3 w2

func main() { fmt.Println("v7 declared") }
