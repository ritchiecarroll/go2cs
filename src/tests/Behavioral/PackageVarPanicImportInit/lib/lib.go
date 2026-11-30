// Package lib panics while initializing a variable.
package lib

import "fmt"

// Table is never built: build panics.
var Table = build()

func build() []int {
	fmt.Println("lib build start")
	panic("lib: bad table")
}

func init() { fmt.Println("init lib must not run") }
