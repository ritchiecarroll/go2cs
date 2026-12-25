package main

import (
	"fmt"
	"u9two/clock"
)

type Tagged[T any] interface{ Name() string }

func main() {
	var a Tagged[int] = clock.Real{}
	var b Tagged[string] = clock.Real{}
	fmt.Println(a.Name(), b.Name())
}
