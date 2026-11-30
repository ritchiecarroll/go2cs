// Package-variable initialization guard: a panic in an imported package's initializer, read from
// main's own initializer.
//
// Go prints the panic and exits 2 before main's variables, any init function or main runs. In C#
// the panic crosses two class constructors (lib's, then main's), so it arrives wrapped twice.
package main

import (
	"fmt"

	"PackageVarPanicImportInit/lib"
)

var size = measure(len(lib.Table))

func measure(n int) int {
	fmt.Println("main var must not run")
	return n
}

func init() { fmt.Println("init main must not run") }

func main() {
	fmt.Println("main must not run", size)
}
