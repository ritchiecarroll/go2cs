package main

import (
	"fmt"

	"example.com/probe/lib"
)

type own struct {
	lib.I
	other
}
type other struct{ lib.Two }

func main() {
	o := &own{lib.New("a"), other{lib.New("c")}}
	fmt.Println(lib.F(o))
}
