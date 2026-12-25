package main

import (
	"fmt"

	"example.com/ea2/lib"
)

type Local struct{}

func (Local) Name() string { return "Local" }

type LF func() int

func (LF) Name() string { return "LF" }

type Namer interface{ Name() string }

// Clash embeds two types with a method Name at one depth: Go gives it none.
type Clash struct {
	Local
	lib.F
}

type Clash2 struct {
	Local
	lib.S
}

type Clash3 struct {
	Local
	LF
}

func main() {
	_, ok := any(Clash{}).(Namer)
	_, okp := any(&Clash{}).(Namer)
	fmt.Println("func of another package", ok, okp)
	_, ok = any(Clash2{}).(Namer)
	fmt.Println("struct of another package", ok)
	_, ok = any(Clash3{}).(Namer)
	fmt.Println("func of this package", ok)
	fmt.Println(Clash{}.Local.Name(), Clash{}.F.Name())
}
