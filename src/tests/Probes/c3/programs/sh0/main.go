package main

import (
	"fmt"

	"sh0/lib"
)

type M struct{ lib.Namer }

func (M) Who() string { return "M.Who" }

type D struct{ Who string }
type T struct {
	Both lib.Both
	M
	D *D
}

func who(n lib.Namer) string { return n.Who() }

func main() {
	t := T{lib.Num{S: "wrong"}, M{}, &D{"d"}}
	fmt.Println(who(t), who(&t))
}
