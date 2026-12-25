package main

import (
	"fmt"

	"example.com/probe/lib"
)

type own struct {
	lib.Two
	n int
}

func (o *own) Set(s string) { o.n++; o.Two.Set(s + "!") }

func main() {
	o := &own{Two: lib.New("a")}
	fmt.Println(lib.Set(o, "b"), o.n)
}
