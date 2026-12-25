package main

import (
	"fmt"
	"tie2/lib"
)

type C struct{}

func (C) Decode() string { return "C" }

type T struct {
	lib.Over
	C
}

func main() {
	_, ok := any(T{}).(interface{ Decode() string })
	fmt.Println(ok)
}
