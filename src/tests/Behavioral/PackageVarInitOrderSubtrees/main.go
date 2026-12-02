// Package-variable initialization guard: Go's order across two independent import subtrees.
//
// main imports b, then c; b imports z and c imports a. Go initializes packages by repeatedly
// taking the first package, sorted by import path, whose imports are all initialized: a, c, z, b,
// then main. A depth-first walk in source import order would give z, b, a, c instead.
package main

import (
	"fmt"

	"PackageVarInitOrderSubtrees/b"
	"PackageVarInitOrderSubtrees/c"
)

var top = trace(b.V + c.V)

func trace(s string) string {
	fmt.Println("main var, after", s)
	return s
}

func init() { fmt.Println("init main") }

func main() {
	fmt.Println("main", top)
}
