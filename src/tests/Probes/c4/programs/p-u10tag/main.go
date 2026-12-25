package main

import (
	"fmt"
	"u10tag/lib"
)

func main() {
	var a lib.Tagged[int] = lib.Same[int, int]{"a"}
	var b lib.Tagged[bool] = lib.Same[string, bool]{"b"}
	fmt.Println(a.Tag(), b.Tag())
}
