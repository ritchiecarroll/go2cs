package main

import (
	"ApproxStringMethodConstraintImport/lib"
	"fmt"
)

// The library's own type at the library's constraint: the library already records the pair.
func main() {
	fmt.Println(lib.Show(lib.Kind("k")), lib.Default)
}
