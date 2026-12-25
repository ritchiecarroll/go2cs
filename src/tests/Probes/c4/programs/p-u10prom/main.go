package main

import (
	"fmt"
	"u10prom/lib"
)

func main() {
	var a lib.Namer = lib.Via[int]{lib.Inner{"a"}, 1}
	var b lib.Namer = lib.Via[string]{lib.Inner{"b"}, "x"}
	fmt.Println(a.Name(), b.Name())
}
