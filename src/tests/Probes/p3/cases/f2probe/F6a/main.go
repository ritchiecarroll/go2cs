package main

import (
	"fmt"

	"P3F6a/lib"
)

func main() {
	var a lib.Keyed = lib.Entry[string, int]{K: "ki", V: 1}
	var b lib.Keyed = lib.Entry[string, bool]{K: "kb", V: true}
	fmt.Println(a.Key(), b.Key())
}
