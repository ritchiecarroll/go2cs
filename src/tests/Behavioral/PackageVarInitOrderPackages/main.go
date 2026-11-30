// Package-variable initialization guard: order across three packages and three files.
//
// Go initializes base (its variables in dependency order across a.go and b.go, then its
// init functions in file order), then mid, then main's variables across Zeta.go, alpha.go
// and main.go (byte order, which is not case-insensitive order), then main's init functions,
// then main.
package main

import (
	"fmt"

	"PackageVarInitOrderPackages/base"
	"PackageVarInitOrderPackages/mid"
)

var M1 = base.Trace("main.M1", Y1+1)

func init() { fmt.Println("init main.go") }

func main() {
	fmt.Println("main", M1, X1, Y1, mid.Sum)
}
