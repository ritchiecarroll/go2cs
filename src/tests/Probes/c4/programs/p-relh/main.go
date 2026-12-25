package main

import (
	"fmt"
	"relh/lib"
)

type X struct{}

func (X) Dec() string { return "x" }

type L struct{ X }
type M struct{ L }
type S struct {
	lib.Far
	M
}

func main() { s := S{}; fmt.Println(s.Dec(), lib.Ask(s), lib.Ask(&s)) }
func (s S) Dec() string { return s.Far.Dec() }
