package main

import (
	"fmt"

	"example.com/probe/lib"
)

type al = lib.Two
type own struct{ al }

func main() {
	o := &own{lib.New("a")}
	fmt.Println(lib.Set(o, "b"), lib.F(o))
}
