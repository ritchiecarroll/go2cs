package main

import (
	"fmt"
	"riv/lib"
)

type T struct{ lib.A }

func (T) seal() string { return "own seal" }

type P struct{ lib.A }

func (*P) seal() string { return "own seal" }

func main() {
	t := T{lib.V{}}
	p := P{lib.V{}}
	fmt.Println(lib.Call(t), "|", lib.Call(&t), "|", lib.Ask(t), "|", lib.Ask(&t), "|", t.seal())
	fmt.Println(lib.Call(p), "|", lib.Call(&p), "|", lib.Ask(p), "|", lib.Ask(&p), "|", p.seal())
}
