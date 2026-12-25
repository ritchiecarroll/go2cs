package main

import (
	"fmt"
	"sealcall/lib"
)

type wrap struct{ lib.Sealed }

func (wrap) Take() int { return 99 }

type middle struct{ wrap }
type top struct {
	middle
	lib.V
}

func main() {
	x := top{V: lib.V{Name: "top"}}
	fmt.Println(x.Decode())
}
