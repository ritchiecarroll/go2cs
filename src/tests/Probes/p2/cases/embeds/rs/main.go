package main

import (
	"fmt"

	"example.com/probe/lib"
)

type named interface{ Name() string }

func main() {
	var n named = lib.NewGen()
	fmt.Println(n.Name(), lib.Is(lib.NewGen()))
}
