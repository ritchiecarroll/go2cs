package main

import (
	"em5/lib"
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
	x := top{V: lib.V{Name: "top"}}
	fmt.Println(x.Decode())
}
