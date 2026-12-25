// form c: the hidden method from one embed, Name from another
package main

import (
	"fmt"

	"P52E/lib"
)

type w struct {
	lib.HoldsLocker
	lib.HoldsNamer
}

func main() {
	v := w{lib.HoldsLocker{Locker: lib.Key{N: "k"}}, lib.HoldsNamer{Namer: lib.Door{N: "d"}}}
	fmt.Println(lib.Use(v), "|", lib.Use(&v))
}
