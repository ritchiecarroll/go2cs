package main

import (
	"fmt"

	"GD/lib"
)

type X struct{}

func (X) Decode() string { return "X.Decode" }

// lib.Direct and X both declare Decode one level down: Go promotes neither.
type DirectLocal struct {
	lib.Direct
	X
}

func has(v any) string {
	if d, ok := v.(lib.Decoder); ok {
		return d.Decode()
	}
	return "none"
}

func main() {
	fmt.Println("DirectLocal", has(DirectLocal{}), has(&DirectLocal{}))
}
