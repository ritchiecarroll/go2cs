package main

import (
	"fmt"

	"ems/lib"
)

type Mine = lib.E

func main() {
	m := lib.Set()
	m["b"] = lib.E{}
	m["c"] = struct{}{}
	m["d"] = Mine{}
	_, ok := any(lib.E{}).(struct{})
	c := make(chan lib.E, 1)
	c <- lib.E{}
	fmt.Println(len(m), ok, <-c)
}
