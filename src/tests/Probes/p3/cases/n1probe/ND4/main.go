package main

import (
	"fmt"

	"go2cs/P3ND4/lib"
)

type Tl struct{ n int }

type own[T any] struct{ Tag string }

type A own[int]

type B lib.Box[Tl]

type C lib.Box[*int]

type D lib.Box[[]int]

type E lib.Box[lib.Box[int]]

type F own[Tl]

func main() {
	var a A
	var b B
	var c C
	var d D
	var e E
	var f F
	fmt.Println(a, b, c, d, e, f)
}
