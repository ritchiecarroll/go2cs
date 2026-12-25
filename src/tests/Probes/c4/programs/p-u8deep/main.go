package main

import (
	"fmt"
	"u8deep/lib"
)

type X struct{}

func (X) Decode() string { return "x" }

type L struct{ X }
type M struct{ L }
type S struct {
	lib.Far
	M
}

func main() { var s S; var d lib.Decoder = s; fmt.Println(d.Decode()) }
