package main

import (
	"fmt"

	"P3G3c/lib"
)

type IG interface{ Get() int }

func main() {
	o := lib.Outer{Mid: &lib.Mid{Box: &lib.Box[int]{V: 4}}}
	var g IG = o
	fmt.Println("outer", o.Twice(), o.V, g.Get())
}
