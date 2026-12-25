package main

import (
	"fmt"

	"P3G3a/lib"
)

type PG interface{ Get() *int }

func main() {
	n := 1
	h := lib.H{Box: &lib.Box[*int]{V: &n}}
	*h.V = 2
	var g PG = h
	fmt.Println("h", n, h.Deref(), *h.Get(), g.Get() == &n)
}
