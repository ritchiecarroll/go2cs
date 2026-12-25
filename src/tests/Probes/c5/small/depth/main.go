package main

import (
	"depth/lib"
	"fmt"
)

type T struct {
	lib.M
	lib.A
}

func main() {
	t := &T{lib.M{A: lib.N("deep")}, lib.N("own")}
	var a lib.A = t
	fmt.Println(a.Name(), t.Name())
}
