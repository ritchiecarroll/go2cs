package main

import (
	"fmt"

	"example.com/probe/lib"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func main() {
	p := &lib.Err{S: "x"}
	z, s := lib.Zero(p)
	fmt.Println(lib.Text(p), lib.Text(&plain{"a"}), z == nil, s)
}
