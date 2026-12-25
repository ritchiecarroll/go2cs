package main

import (
	"fmt"

	"P3F4e/lib"
)

func main() {
	var a lib.Namer = &lib.ViaStruct[int]{Base: lib.Base{ID: "si"}}
	var b lib.Namer = &lib.ViaStruct[string]{Base: lib.Base{ID: "ss"}}
	fmt.Println(a.Name(), b.Name())
}
