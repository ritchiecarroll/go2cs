package main

import (
	"fmt"

	"probe/lib"
)

type u struct{ s string }

func (x *u) Mark() string { return x.s }

func main() {
	fmt.Println(lib.Use([]u{{"a"}}))
}
