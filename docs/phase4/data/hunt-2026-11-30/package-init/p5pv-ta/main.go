package main

import (
	"fmt"

	"go2cs/probe/lib"
)

var table = build()

func build() map[string]int {
	fmt.Println("main: build table")
	return map[string]int{"a": 1}
}

var mode string

func init() {
	mode = "ready"
	fmt.Println("main: init")
}

func Mode() string { return mode + lib.Name() }

func main() {
	fmt.Println(Mode(), table["a"])
}
