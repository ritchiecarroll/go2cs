package main

import (
	"fmt"

	"m7a/lib"
)

// control: the interface with an unexported method of another package, embedded directly only
type S10c struct{ lib.HTri }

func (s *S10c) Name() string { return "S10c.Name" }

// and with nothing declared by the struct
type S10e struct{ lib.HTri }

func main() {
	s := S10c{lib.HT{S: "direct", V: 2}}
	e := S10e{lib.HT{S: "direct", V: 4}}
	var h lib.HTri = &s
	fmt.Println(h.Name(), h.Other(), lib.UseHidden(h))
	var a any = &s
	if x, ok := a.(lib.HTri); ok {
		fmt.Println("ptr", x.Name(), x.Other(), lib.UseHidden(x))
	} else {
		fmt.Println("ptr -")
	}
	a = s
	_, ok := a.(lib.HTri)
	fmt.Println("value", ok)
	a = e
	if x, ok := a.(lib.HTri); ok {
		fmt.Println("plain", x.Name(), x.Other(), lib.UseHidden(x))
	}
}
