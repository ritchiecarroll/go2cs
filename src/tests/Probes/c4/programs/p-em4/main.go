package main

import (
	"em4/lib"
	"fmt"
)

type taker struct{}

func (*taker) Take() int { return 99 }

type low struct {
	taker
	lib.Sealed
}
type side struct{ lib.V }
type middle struct {
	low
	side
}
type top struct {
	middle
	lib.V
}

func main() {
	fmt.Println(lib.Ask(top{V: lib.V{Name: "top"}}))
}
