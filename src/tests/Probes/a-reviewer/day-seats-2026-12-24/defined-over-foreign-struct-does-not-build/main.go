// A conversion to a type defined over a foreign struct.
package main

import (
	"fmt"

	"fn2/lib"
	"fn2/mid"
)

func main() {
	s := mid.ToStamp(mid.MKey{9, "s"})
	fmt.Println(s, s.Who(), mid.FromStamp(s), mid.StampOf(lib.Key{1, "a"}), mid.KeyOf(s).Who())
}
