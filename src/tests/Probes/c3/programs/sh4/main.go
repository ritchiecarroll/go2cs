package main

import (
	"fmt"

	"sh4/lib"
)

type M struct{ lib.Namer }

func (M) Who() string { return "M.Who" }

type D struct{ Who string }
type E struct{ D }
type T struct {
	Namer lib.Namer
	M
	E
}

func who(n lib.Namer) string { return n.Who() }

func main() {
	t := T{lib.Num{S: "wrong"}, M{}, E{D{"d"}}}
	fmt.Println(who(t), who(&t))
}
