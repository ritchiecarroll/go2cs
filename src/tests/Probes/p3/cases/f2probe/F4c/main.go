package main

import (
	"fmt"

	"P3F4c/lib"
)

func main() {
	var a lib.Namer = lib.ViaPtr[int]{PBase: &lib.PBase{ID: "pi"}}
	var b lib.Namer = lib.ViaPtr[string]{PBase: &lib.PBase{ID: "ps"}}
	fmt.Println(a.Name(), b.Name())
}
