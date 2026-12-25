package main

import (
	"fmt"

	"example.com/wit/lib"
)

type tag struct{ n int }

func (t tag) Label() string { return fmt.Sprint("t", t.n) }
func (t tag) Size() int     { return t.n }

func main() {
	var a any = lib.Hold(tag{1}, tag{0}, tag{3})
	_, same := a.(*lib.Holder[tag])
	fmt.Printf("%T %v\n", a, same)
	switch h := a.(type) {
	case *lib.Holder[tag]:
		fmt.Println("holder", h.Text())
	default:
		fmt.Println("default")
	}
	var b any = lib.Same(tag{1}, tag{0}, tag{3})
	_, same = b.(*lib.Holder[tag])
	fmt.Println(same)
}
