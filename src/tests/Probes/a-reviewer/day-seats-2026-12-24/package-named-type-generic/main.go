// A generic type named like its package, whose package imports a subpackage of its own.
package main

import (
	"fmt"

	"ps3/gen"
	"ps3/parts"
	"ps3/tank"
)

func main() {
	for i, l := range tank.Run() {
		fmt.Println("tank", i+1, l)
	}
	for i, l := range gen.Run() {
		fmt.Println("gen", i+1, l)
	}
	gi := gen.New(4)
	gi.Set(9)
	ti := tank.New("s")
	ti.Set("t")
	fmt.Println("second package:", parts.Held[int](gi), "|", gi.Name(), gi.Get(), "|", parts.Held[string](ti), fmt.Sprintf("| %T %T", gi, ti))
}
