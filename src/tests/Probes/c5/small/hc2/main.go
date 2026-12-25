package main

import (
	"fmt"

	"example.com/hc2/lib"
)

type mine struct{ lib.Outer }
type mine2 struct{ lib.Gen[string] }

func main() {
	var o lib.Outer
	o.Name = "n"
	fmt.Println(o.Gen.Get(), o.Tag())
	f := o.Gen.Tag
	h := o.Gen.Get
	fmt.Println(f(), h())
	m, m2 := mine{o}, mine2{o.Gen}
	fmt.Println(m.Get(), m2.Get(), m.Tag(), m2.Tag())
	k, l := m2.Tag, m2.Get
	r := m.Get
	fmt.Println(r())
	fmt.Println(k(), l())
}
