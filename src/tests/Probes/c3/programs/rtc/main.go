package main

import (
	"fmt"
	"runtime/cgo"
)

func main() {
	h := cgo.NewHandle("x")
	fmt.Println(h.Value())
	h.Delete()
}
