package main

import (
	"fmt"

	"P3G3b/lib"
)

type PG interface{ Get() *int }

func main() {
	n := 1
	hv := &lib.HV{Box: lib.Box[*int]{V: &n}}
	hv.Bump()
	*hv.V += 10
	var g PG = hv
	fmt.Println("hv", n, *hv.Get(), g.Get() == &n)
}
