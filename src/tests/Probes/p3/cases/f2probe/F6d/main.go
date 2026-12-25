package main

import (
	"fmt"

	"P3F6d/lib"
)

func main() {
	var b lib.Tagged[bool] = lib.Same[string, bool]{}
	fmt.Println(b.Tag())
}
