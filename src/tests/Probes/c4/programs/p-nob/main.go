package main

import (
	"fmt"
	"nob/lib2"
)

type Mid struct {
	lib2.V1
	lib2.T1
}
type Deep struct{ Mid }
type Seal struct{ lib2.Str }
type T struct {
	Seal
	lib2.Str
	Deep
}

func main() {
	t := T{Str: "s"}
	var e any = t
	_, ok := e.(lib2.E)
	fmt.Println(ok, lib2.Show(t))
}
