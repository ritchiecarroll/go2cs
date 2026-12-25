package main

import (
	"fmt"

	"example.com/probe/lib"
)

type own struct{ *lib.Deep }

func main() {
	o := &own{lib.NewDeep("a")}
	fmt.Println(lib.Set(o, "b"), lib.F(o))
}
