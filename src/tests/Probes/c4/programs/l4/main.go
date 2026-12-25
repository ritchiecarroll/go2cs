package main

import (
	"example.com/l4/base"
)

type S struct{ base.B }
type U struct {
	base.B
	S
}

func main() {
	var u U
	_ = u
	println("ok")
}
