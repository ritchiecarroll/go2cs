package main

import (
	"fmt"

	"example.com/probe/lib"
)

type a1 struct {
	lib.M
	lib.Sealed
}
type a2 struct {
	lib.Counted
	lib.Sealed
}
type a3 struct {
	lib.Counted
	holder
}
type a4 struct {
	n int
	lib.Sealed
}
type holder struct{ lib.Sealed }

func main() {
	v := lib.V{N: "v"}
	fmt.Println(lib.Ask(a1{Sealed: v}))
	fmt.Println(lib.Ask(&a1{Sealed: v}))
	fmt.Println(lib.Ask(a2{Sealed: v}))
	fmt.Println(lib.Ask(&a2{Sealed: v}))
	fmt.Println(lib.Ask(a3{holder: holder{v}}))
	fmt.Println(lib.Ask(&a3{holder: holder{v}}))
	fmt.Println(lib.Ask(a4{Sealed: v}))
	fmt.Println(lib.Ask(&a4{Sealed: v}))
}
