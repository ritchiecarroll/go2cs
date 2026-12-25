package main

import (
	"fmt"

	"t2/lib/x"
	"t2/lib_x"
)

type other = lib_x.Conn
type S struct {
	x.Conn
	other
}

func main() {
	var c x.Conn = &S{x.V{}, lib_x.V{}}
	var d lib_x.Conn = &S{x.V{}, lib_x.V{}}
	fmt.Println(c.A(), d.B())
}
