package main

import (
	"fmt"

	"P3F4d/lib"
)

func main() {
	var a lib.Namer = lib.Deep[int]{Mid: lib.Mid{Base: lib.Base{ID: "di"}}}
	var b lib.Namer = lib.Deep[string]{Mid: lib.Mid{Base: lib.Base{ID: "ds"}}}
	fmt.Println(a.Name(), b.Name())
}
