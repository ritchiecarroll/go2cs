package main

import (
	"fmt"

	"go2cs/P3ND3/lib"
)

type Tl struct{ n int }

type own[T any] struct{ Tag string }

// Defined over this package's generic struct, another package's plain struct, and another package's generic struct.
type OverOwn own[*Tl]

type OverPlain lib.Plain

type OverForeign lib.Box[int]

func main() {
	var a OverOwn
	a.Tag = "own"
	var b OverPlain
	b.Tag = "plain"
	fmt.Println(a.Tag, b.Tag)
	var c OverForeign
	c.Tag = "foreign"
	fmt.Println(c.Tag)
}
