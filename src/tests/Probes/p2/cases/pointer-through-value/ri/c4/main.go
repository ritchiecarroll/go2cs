package main

import (
	"fmt"

	"example.com/probe/lib"
)

type own struct{ lib.Two }

func (o own) Name() string { return "own " + o.Two.Name() }

func main() {
	o := &own{lib.New("a")}
	fmt.Println(lib.Set(o, "b"), lib.F(o))
}
