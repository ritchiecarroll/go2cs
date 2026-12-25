package main

import (
	"fmt"

	"go2cs/P3ND2/lib"
)

type Tl struct{ n int }

type Defined lib.Box[*Tl]

type DefinedInt lib.Box[int]

func main() {
	var d Defined
	d.Tag = "l"
	e := DefinedInt{Tag: "e"}
	fmt.Println(d.Tag, e.Tag)
}
