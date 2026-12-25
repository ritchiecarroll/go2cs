package main

import (
	"fmt"
	"u10two/lib"
)

func main() {
	var a lib.Keyed = lib.Entry[string, int]{"a", 1}
	var b lib.Keyed = lib.Entry[string, bool]{"b", true}
	fmt.Println(a.Key(), b.Key())
}
