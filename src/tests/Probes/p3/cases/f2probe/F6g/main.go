package main

import (
	"fmt"

	"P3F6g/lib"
)

func main() {
	var a lib.Keyed = lib.Entry[string, int]{K: "ki", V: 1}
	fmt.Println(a.Key())
}
