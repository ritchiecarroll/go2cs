package main

import (
	"fmt"

	"example.com/w8/lib"
)

type tag struct{ n int }

func (t tag) Label() string { return fmt.Sprint("tag", t.n) }
func (t tag) Size() int     { return t.n }

func main() {
	var a any = lib.Hold(tag{1}, tag{0}, tag{3})
	h, same := a.(*lib.Holder[tag])
	fmt.Println(same, h != nil)
	switch h := a.(type) {
	case *lib.Holder[tag]:
		fmt.Println("holder", h.All())
	default:
		fmt.Printf("something else: %T\n", h)
	}
}
