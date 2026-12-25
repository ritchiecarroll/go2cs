package main

import (
	"example.com/l2/base"
	"fmt"
)

type S struct{ base.B }
type U struct {
	fmt.Stringer
	S
	*base.C
}

func main() {
	var u U
	_ = u
	println("ok")
}
