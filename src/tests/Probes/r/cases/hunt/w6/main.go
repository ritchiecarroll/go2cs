package main

import (
	"fmt"

	"example.com/w6/lib"
)

type aller interface{ All() string }

type tag struct{ n int }

func (t tag) Label() string { return fmt.Sprint("tag", t.n) }
func (t tag) Size() int     { return t.n }

func main() {
	var a aller = lib.Hold(tag{1}, tag{0}, tag{3})
	fmt.Println(a.All())
	_, same := a.(*lib.Holder[tag])
	fmt.Println(same)
	switch h := any(a).(type) {
	case *lib.Holder[tag]:
		fmt.Println("holder", h.All())
	default:
		fmt.Printf("something else: %T\n", h)
	}
}
