package main

import (
	"fmt"
	"ident/lib"
)

type T struct{ lib.A }

func (T) seal() string { return "mine" }

func main() {
	fmt.Println(lib.Call(T{lib.New()}), T{}.seal())
}
