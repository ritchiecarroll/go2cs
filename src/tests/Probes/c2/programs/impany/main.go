package main

import (
	"fmt"

	"example/impany/any"
	"example/impany/slice"
)

func main() {
	list := []interface{}{any.Any{URL: "a"}, slice.T{N: 2}}
	fmt.Println(list...)
}
