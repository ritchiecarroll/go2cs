package main

import (
	"fmt"

	"xp6/lib"
)

type own struct {
	lib.Base
	name string
}

func main() {
	o := &own{name: "o"}
	fmt.Println("func", lib.Mark(o), o.Sum)
	b := &lib.Base{}
	fmt.Println("lib's own type", lib.Holder[*lib.Base]{V: b}.Bump(), lib.NewHolder(b).Twice(), b.Sum)
	fmt.Println("constructor", lib.NewHolder(o).Twice(), o.Sum)
	h := lib.Holder[*own]{V: o}
	fmt.Println("literal", h.Bump(), h.Twice(), o.Sum)
}
