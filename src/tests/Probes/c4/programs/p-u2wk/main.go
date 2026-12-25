package main

import (
	"fmt"
	"u2wk/lib"
)

type U struct{ lib.T }
type J struct{ lib.I }
type S struct{ lib.Un }

func (U) m() string { return "main.m" }

func main() {
	u := U{}
	fmt.Println(lib.CallM(u.T), u.m())
	fmt.Println(lib.CallM(J{lib.T{}}))
	fmt.Println(lib.UseMarker(S{}))
	_, ok := any(u).(lib.I)
	fmt.Println(ok)
}
