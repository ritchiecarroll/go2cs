package main

import (
	"fmt"

	"example.com/w2/lib"
)

type aller interface{ All(string) int }

func main() {
	x, y := &lib.Item{}, &lib.Item{}
	var h *lib.Holder[*lib.Item] = lib.Hold(x, y)
	var a aller = h
	fmt.Println(a.All("three"), x.Name, y.Name)
	_, same := a.(*lib.Holder[*lib.Item])
	fmt.Println(same)
}
