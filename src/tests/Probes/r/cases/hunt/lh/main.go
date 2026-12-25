package main

import (
	"fmt"

	"lh/lib"
)

func show(n lib.Namer) string { return n.Name() }

func main() {
	var a lib.Namer = lib.Hidden
	var b lib.Namer = lib.Shown
	h := lib.New()
	fmt.Println(a.Name(), b.Name(), show(h.Part), show(lib.Hidden))
	var p lib.Namer = &lib.Shown
	fmt.Println(p.Name(), show(&lib.Hidden), show(&h.Part))
	fmt.Println(a == lib.Namer(lib.Hidden), b == nil)
}
