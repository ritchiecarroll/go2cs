package main

import (
	"example.com/l3/base"
)

type U struct {
	*base.C
	base.B
}

func main() {
	var u U
	_ = u
	println("ok")
}
