// The hidden method comes from one interface field and Name from another.
package main

import (
	"fmt"

	"P52C/lib"
)

type splitHolds struct {
	*lib.HoldsLocker
	lib.HoldsNamer
}
type splitNamed struct {
	*lib.NamedLocker
	lib.HoldsNamer
}
type splitValue struct {
	lib.HoldsLocker
	lib.HoldsNamer
}

func main() {
	d := lib.Door{N: "d"}
	hl := lib.HoldsLocker{Locker: lib.Key{N: "k"}}
	nl := lib.NamedLocker(hl)
	hn := lib.HoldsNamer{Namer: d}
	a, b, c := splitHolds{&hl, hn}, splitNamed{&nl, hn}, splitValue{hl, hn}
	fmt.Println(1, lib.Use(a), "|", lib.Use(&a))
	fmt.Println(2, lib.Use(b), "|", lib.Use(&b))
	fmt.Println(3, lib.Use(c), "|", lib.Use(&c))
}
