package main

import (
	"fmt"

	"example.com/probe/lib"
)

type own struct{ lib.I }

func main() {
	o := &own{lib.New("a")}
	fmt.Println(lib.Holder[*own]{V: o}.Get())
}
