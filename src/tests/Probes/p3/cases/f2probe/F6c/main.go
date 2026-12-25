package main

import (
	"fmt"

	"P3F6c/lib"
)

func main() {
	var a lib.Tagged[int] = lib.Same[int, int]{}
	var b lib.Tagged[bool] = lib.Same[string, bool]{}
	fmt.Println(a.Tag(), b.Tag())
}
