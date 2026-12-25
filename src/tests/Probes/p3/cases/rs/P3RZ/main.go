package main

import (
	"fmt"

	"P3RZ/lib/zlib"
)

type byValue struct{ zlib.V }

// Go: Decode is V's, two levels down. Inner2's, from the interface, is three down.
type top struct {
	zlib.Inner2
	byValue
}

func main() {
	var t top
	t.Name = "v"
	fmt.Println(t.Name)
}
