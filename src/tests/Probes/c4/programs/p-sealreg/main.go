package main

import (
	"fmt"
	"sealreg/lib"
)

type wrap struct{ lib.Sealed }

func (wrap) Take() int { return 99 }

type middle struct{ wrap }
type top struct {
	middle
	lib.V
}

func main() {
	fmt.Println(lib.Ask(top{V: lib.V{Name: "top"}}))
}
