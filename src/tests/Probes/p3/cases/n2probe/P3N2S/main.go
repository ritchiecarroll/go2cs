package main

import (
	"fmt"

	"P3N2S/lib"
)

type h1 struct{ *lib.PtrIn }

func f1(h h1) {
	defer h.IncR()
	h.Reset()
}

func main() {
	a := h1{lib.NewPtrIn()}
	f1(a)
	fmt.Println(a.N())
}
