package main

import (
	"fmt"

	"fa6/lib"
)

type Hid lib.Hid
type low lib.Hid
type P lib.Pub

func main() {
	h, l := Hid(lib.Make()), low(lib.Make())
	fmt.Println(h == lib.Raw(), lib.Raw() == l, lib.Make() == lib.Raw())
	p := P(lib.MkPub())
	fmt.Println(p == lib.Plain(), lib.Plain() != p)
	switch lib.Raw() {
	case h:
		fmt.Println("h")
	}
	r := lib.Raw()
	r = h
	h2 := Hid(r)
	fmt.Println(r, h2)
}
