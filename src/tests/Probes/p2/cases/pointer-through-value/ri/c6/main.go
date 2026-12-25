package main

import (
	"fmt"

	"example.com/probe/lib"
)

type low struct{ lib.Two }
type own struct{ *low }

func main() {
	o := &own{&low{lib.New("a")}}
	fmt.Println(lib.Set(o, "b"), lib.F(o))
}
