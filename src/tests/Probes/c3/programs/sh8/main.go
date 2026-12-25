package main

import (
	"fmt"

	"sh8/lib"
)

type D struct{ Who string }
type E struct{ D }
type T struct {
	lib.Namer
	E
	Both lib.Both
}

func who(n lib.Namer) string { return n.Who() }

func main() {
	t := T{lib.Num{S: "right"}, E{D{"d"}}, lib.Num{S: "wrong"}}
	fmt.Println(who(t), who(&t))
}
