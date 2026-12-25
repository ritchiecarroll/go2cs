package main

import (
	"fmt"

	"sh7/lib"
)

type D struct{ Who string }
type E struct{ D }
type T struct {
	Both lib.Both
	lib.Namer
	E
}

func who(n lib.Namer) string { return n.Who() }

func main() {
	t := T{lib.Num{S: "wrong"}, lib.Num{S: "right"}, E{D{"d"}}}
	fmt.Println(who(t), who(&t))
}
