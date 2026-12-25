package main

import (
	"fmt"

	"example.com/probe/lib"
)

func main() {
	o := lib.NewWrap("a")
	fmt.Println(lib.F(o))
}
