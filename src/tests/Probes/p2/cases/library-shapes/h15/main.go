package main

import (
	"fmt"

	"example.com/probe/lib"
)

type Sealed struct{ lib.Sealed }

type Doc struct{ Sealed }

func main() {
	var v any = Doc{Sealed{lib.Seal{S: "d"}}}
	_, ok := v.(lib.Sealed)
	_, named := v.(interface{ Name() string })
	fmt.Println(ok, named)
}
