package main

import (
	"fmt"

	"example.com/hd/lib"
)

func main() {
	var o lib.Outer
	p := &o
	fmt.Println(o.Get())
	f := o.Get
	fmt.Println(f(), p.Get())
	g := o.Tag
	fmt.Println(g())
}
