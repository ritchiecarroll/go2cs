package main

import (
	"fmt"

	"pm/lib"
)

func main() {
	var o lib.Outer
	fmt.Println(o.AnonP(struct{ Y int }{2}), o.Anon(), o.Plain())
}
