// A plain field of the interface's name on the struct above.
package main

import (
	"fmt"
	"m8/lib"
)

type wrap struct{ lib.Namer }
type S struct {
	wrap
	Namer string
}

func main() {
	s := S{wrap{lib.N{S: "f"}}, "field"}
	fmt.Println("01", s.Name(), s.Namer)
	var n lib.Namer = s
	fmt.Println("02", n.Name())
	_, ok := any(s).(lib.Namer)
	fmt.Println("03", ok)
}
