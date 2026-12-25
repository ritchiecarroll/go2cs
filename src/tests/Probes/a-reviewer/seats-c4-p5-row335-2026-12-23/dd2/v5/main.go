// A defined type over the defined type, and a struct that embeds it.
package main

import (
	"fmt"

	"dd2/lib"
)

type w struct{ lib.X }

type D w

type D2 D

type S struct{ D }

type SP struct{ *D2 }

func main() { fmt.Println("v5 declared") }
