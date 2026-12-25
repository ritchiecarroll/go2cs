package main

import (
	"fmt"

	"sh6/lib"
)

type M struct{ lib.Namer }

func (M) Who() string { return "M.Who" }

type D struct{ Who string }
type E struct{ *D }
type T struct {
	Both lib.Both
	M
	*E
}

func who(n lib.Namer) string { return n.Who() }

func main() {
	t := T{lib.Num{S: "wrong"}, M{}, &E{&D{"d"}}}
	fmt.Println(who(t), who(&t))
}
