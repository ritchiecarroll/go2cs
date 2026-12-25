package main

import (
	"fmt"

	"example.com/keptclosed/lib"
)

func main() {
	var e1 lib.Tagged[int] = lib.Same[int, int]{}
	var e2 lib.Tagged[bool] = lib.Same[string, bool]{}
	fmt.Println(e1.Tag(), e2.Tag())
}
