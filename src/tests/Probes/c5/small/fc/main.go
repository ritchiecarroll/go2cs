package main

import (
	"fmt"

	"example.com/fc/lib"
)

type Sealer interface{ seal() string }
type Both interface {
	lib.A
	Sealer
}

func main() { var b Both; fmt.Println(b == nil) }
