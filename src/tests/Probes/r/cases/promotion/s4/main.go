package main

import (
	"fmt"

	"s4/lib"
	"s4/lib2"
)

// The C types are converted to Sealed here as well; the others are only asserted.
type Mine struct {
	*lib2.A2
	lib2.A1
}
type MineV struct {
	lib2.A2v
	lib2.A1
}
type MineC MineV2
type MineV2 struct {
	lib2.A2v
	lib2.A1
}

func show(name string, v, p any) { fmt.Println(name, lib2.IsSealed(v), lib2.IsSealed(p)) }

func main() {
	show("One", lib.One{}, &lib.One{})
	show("Twice", lib.Twice{A2: &lib2.A2{A1: &lib2.A1{}}}, &lib.Twice{A2: &lib2.A2{A1: &lib2.A1{}}})
	show("TwiceV", lib.TwiceV{}, &lib.TwiceV{})
	show("Local", lib.Local{}, &lib.Local{})
	show("Mine", Mine{A2: &lib2.A2{A1: &lib2.A1{}}}, &Mine{A2: &lib2.A2{A1: &lib2.A1{}}})
	show("MineV", MineV{}, &MineV{})
	show("MineC", MineC{}, &MineC{})
	fmt.Println(lib2.Seal(MineC{}), lib2.Seal(&MineC{}))
}
