package main

import (
	"fmt"
	"runtime/debug"

	"example.com/k3/a"
)

var s = string(debug.Stack())

func main() { fmt.Println(a.X); fmt.Println(s) }
