package main

import (
	"fmt"

	"example.com/probe/lib"
)

type own struct{ lib.I }

func try(f func()) {
	defer func() { fmt.Println(recover()) }()
	f()
}

func main() {
	var o *own
	try(func() { lib.F(o) })
	o = &own{}
	try(func() { lib.F(o) })
	o.I = lib.New("q")
	fmt.Println(lib.F(o))
}
