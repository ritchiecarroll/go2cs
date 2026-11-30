// Package b imports z.
package b

import (
	"fmt"

	"PackageVarInitOrderSubtrees/z"
)

// V reads z's variable, so z is initialized first.
var V = trace("b", z.V)

func trace(s, dep string) string {
	fmt.Println(s, "var, after", dep)
	return s
}

func init() { fmt.Println("init b") }
