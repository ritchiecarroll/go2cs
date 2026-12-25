package main

import (
	"fmt"
	"time"

	"fv1/lib"
)

type own int

func (o own) String() string { return "own" }

func main() {
	fmt.Println(lib.Show(time.Second), lib.Show[time.Duration](time.Minute), lib.Show(own(1)), lib.Show(lib.ID(2)))
	g := lib.Show[own]
	h := lib.Show[lib.ID]
	fmt.Println(g(1), h(2), lib.Apply(own(3), lib.Show[own]), lib.Apply(lib.ID(4), lib.Show[lib.ID]))
	f := lib.Show[time.Duration]
	fmt.Println(f(time.Hour), lib.Apply(time.Millisecond, lib.Show[time.Duration]), lib.Apply(time.Millisecond, lib.Show))
}
