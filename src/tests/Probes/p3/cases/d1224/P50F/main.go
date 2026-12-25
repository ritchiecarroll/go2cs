package main

import (
	"fmt"

	"P50F/lib"
)

type mine lib.Holds
type overMine struct{ *mine }

func main() {
	m := mine(lib.Holds{Gate: lib.Door{N: "d"}})
	om := overMine{&m}
	fmt.Println(lib.Use(om), "|", lib.Use(&om))
}
