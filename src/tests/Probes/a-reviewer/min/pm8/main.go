package main

import (
	"fmt"

	"pm8/lib"
)

func main() {
	o := lib.NewOuter()
	f := o.Gen.Get
	fmt.Println(f())
	g := o.Gen.Tag
	fmt.Println(g())
}
