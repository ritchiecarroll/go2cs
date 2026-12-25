package main

import (
	"fmt"

	"example.com/w5/lib"
)

type aller interface{ All() string }

type tag struct{ n int }

func (t tag) Label() string { return fmt.Sprint("tag", t.n) }
func (t tag) Size() int     { return t.n }

func main() {
	var h *lib.Holder[tag] = lib.Hold(tag{1}, tag{0}, tag{3})
	var a aller = h
	fmt.Println(a.All())
	_, same := a.(*lib.Holder[tag])
	fmt.Println(same)

	var i *lib.Holder[lib.Both] = lib.Hold[lib.Both](tag{1}, tag{0}, tag{3})
	a = i
	fmt.Println(a.All())
	switch a.(type) {
	case *lib.Holder[lib.Both]:
		fmt.Println("holder of an interface")
	default:
		fmt.Println("something else")
	}
}
