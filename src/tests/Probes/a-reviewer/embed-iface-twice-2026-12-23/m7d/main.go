package main

import (
	"fmt"

	"m7d/lib"
)

// control: a method value of a method promoted from a directly embedded interface, the struct declaring another by pointer
type D1 struct{ lib.Tri }

func (d *D1) A() string { return "D1.A" }

func main() {
	d := D1{lib.T3{S: "direct"}}
	fb := d.B
	fmt.Println(fb(), d.A())
}
