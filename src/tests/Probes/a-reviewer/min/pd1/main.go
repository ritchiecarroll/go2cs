package main

import (
	"fmt"

	"pd1/lib"
)

type inner struct{ Name string }
type near struct{ inner }
type both struct {
	lib.Far
	near
}

func main() {
	b := both{}
	b.Far.Name = "far"
	b.near.Name = "near"
	fmt.Println("read", b.Name)
	b.Name = "x"
	fmt.Println("write", b.Far.Name, b.near.Name)
	p := &b.Name
	*p = "y"
	fmt.Println("addr", b.Far.Name, b.near.Name)
}
