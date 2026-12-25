package main

import (
	"fmt"

	"example.com/probe/lib"
)

type x struct {
	lib.HoldsLocker
	lib.HoldsTitler
}

func main() {
	d := lib.Door{"d"}
	v := x{lib.HoldsLocker{d}, lib.HoldsTitler{d}}
	fmt.Println(lib.Use(v), "|", lib.Use(&v))
}
