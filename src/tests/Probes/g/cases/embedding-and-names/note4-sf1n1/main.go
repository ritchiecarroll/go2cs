package main

import (
	"fmt"

	"sf1n1/lib"
)

type Outer struct{ lib.Handle }

func main() {
	o := &Outer{lib.NewHandle("p")}
	ov := Outer{lib.NewHandle("v")}
	f := o.Decode
	fmt.Println(o.Decode(), ov.Decode(), o.N(), ov.N(), f())
}
