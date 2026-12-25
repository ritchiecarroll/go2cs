package main

import (
	"fmt"
)

type B struct{ fmt.Stringer }
type S struct{ B }
type U struct {
	*B
	S
}

func main() {
	var u U
	_ = u
	println("ok")
}
