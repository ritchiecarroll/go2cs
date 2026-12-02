// Package c imports a.
package c

import (
	"fmt"

	"PackageVarInitOrderSubtrees/a"
)

// V reads a's variable, so a is initialized first.
var V = trace("c", a.V)

func trace(s, dep string) string {
	fmt.Println(s, "var, after", dep)
	return s
}

func init() { fmt.Println("init c") }
