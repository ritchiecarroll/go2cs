package main

import (
	"fmt"
	"hid/lib"
)

type X struct{}

func (X) Decode() string { return "x" }

type L struct{ X }
type M struct{ L }
type S struct {
	lib.Far
	M
}
type T struct {
	lib.Far
	lib.Far2
}
type LF struct{ lib.Far2 }
type U struct {
	lib.Far
	LF
}

func main() {
	var s S
	var t T
	var u U
	for _, d := range []lib.Decoder{s, &s, t, &t, u, &u} {
		fmt.Println(d.Decode(), lib.Ask(d))
	}
}
