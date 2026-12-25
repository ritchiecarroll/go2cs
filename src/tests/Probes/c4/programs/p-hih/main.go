package main

import (
	"fmt"
	"hih/lib"
)

type X struct{}

func (X) Decode() string { return "x" }

type L struct{ X }
type M struct{ L }
type N struct{ M }
type S struct {
	lib.Held
	N
}

func main() {
	s := S{Held: lib.NewHeld("held")}
	fmt.Println(s.Decode(), lib.Ask(s), lib.Ask(&s))
}
