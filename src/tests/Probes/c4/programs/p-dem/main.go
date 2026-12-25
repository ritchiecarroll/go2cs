package main

import (
	"dem/lib"
	"fmt"
)

type Two struct {
	lib.O
	lib.M
}
type G struct{ lib.Gen[int] }
type One struct{ lib.M }
type Def One

func main() {
	fmt.Println(lib.Take(Two{}), lib.Take(G{}), lib.Take(Def{}), lib.Take(One{}))
}
