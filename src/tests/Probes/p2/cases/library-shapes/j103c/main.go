package main

import (
	"fmt"

	"example.com/probe/lib"
)

type Sealed struct{ lib.Sealed }
type Doc struct{ Sealed }
type PDoc struct{ *Sealed }
type Via struct {
	lib.SealBox
	Sealed bool
}
type GD[T any] struct {
	Sealed
	v T
}

func take[S lib.Sealed](s S) string { return lib.Use(s) }

func main() {
	seal := lib.Seal{S: "abc"}
	s := Sealed{seal}
	d := Doc{s}
	var x lib.Sealed = d
	var y lib.Sealed = &d
	fmt.Println(lib.Use(x), lib.Use(y), lib.Use(PDoc{&s}), lib.Use(&PDoc{&s}), lib.Use(Via{lib.SealBox{Sealed: seal}, true}))
	fmt.Println(take(d), take(&d), take[lib.Sealed](d), lib.Use(GD[int]{s, 1}), lib.Use(&GD[string]{s, ""}))
	for _, v := range []any{x, y, d, &d, PDoc{&s}, GD[int]{s, 2}} {
		fmt.Println(lib.Is(v))
	}
	m := map[lib.Sealed]int{x: 1}
	fmt.Println(m[d], x == lib.Sealed(d))
}
