package main

import (
	"fmt"

	"P3F6e/lib"
)

func main() {
	var a lib.Tagged[int] = lib.Same[int, int]{}
	fmt.Println(a.Tag())
}
