package main

import (
	"example.com/l5/base"
)

type S struct{ base.B }
type U struct {
	S
	base.C
}

func main() {
	var u U
	_ = u
	println("ok")
}
