package main

import (
	"fmt"

	"example.com/n9/lib"
)

type h1 struct{ *lib.PtrIn }

func plain(h h1) {
	defer h.Bump()
}

func swapped(h h1) {
	defer h.Bump()
	h.Swap()
}

func main() {
	a := h1{lib.NewPtrIn()}
	plain(a)
	fmt.Println(a.Get())
	b := h1{lib.NewPtrIn()}
	swapped(b)
	fmt.Println(b.Get())
}
