// A method of an embedded interface hides a deeper field of the same name.
package main

import (
	"fmt"

	"rw4/lib"
)

type Namer interface{ Name() string }

type nm string

func (n nm) Name() string { return string(n) }

type W3 struct {
	lib.Y3
	Namer
}

func main() {
	w := W3{Namer: nm("method")}
	fmt.Println(w.Name())
}
