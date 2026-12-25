package main

import (
	"fmt"

	"P3RK/lib"
)

type own struct{ lib.V }

// The example of the Known issues bullet.
type doc struct {
	lib.Inner
	own
}

func main() {
	fmt.Println(lib.IsSealed(doc{own: own{lib.V{Name: "v"}}}), lib.IsSealed(&doc{own: own{lib.V{Name: "v"}}}))
}
