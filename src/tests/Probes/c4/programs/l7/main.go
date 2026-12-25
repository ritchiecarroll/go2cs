package main

import (
	"example.com/l7/base"
)

type U struct {
	base.B
	base.D
}

func main() {
	var u U
	_ = u
	println("ok")
}
