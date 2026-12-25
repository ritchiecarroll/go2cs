package main

import (
	"fmt"

	"example.com/probe/lib"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func main() {
	fmt.Println(lib.Box[*lib.Err]{V: &lib.Err{S: "x"}}.Text())
}
