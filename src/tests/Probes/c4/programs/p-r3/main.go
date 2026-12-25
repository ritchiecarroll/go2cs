package main

import (
	"fmt"
	"r3/lib"
)

type wrap struct{ lib.Sealed }

func (wrap) Take() int { return 99 }

type side struct{ lib.V }
type middle struct {
	wrap
	side
}
type below struct{ lib.V }
type top struct {
	middle
	below
}

func main() {
	fmt.Println(lib.Ask(top{below: below{lib.V{Name: "top"}}}))
}
