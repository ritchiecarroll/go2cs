// Package-variable initialization guard: a panicking initializer.
//
// Go runs the initializers before init and main. The first prints; the second panics,
// so neither init nor main runs and the program exits 2 with Go's panic message.
package main

import "fmt"

var first = note("first")
var table = build()

func note(s string) string {
	fmt.Println("init var", s)
	return s
}

func build() []int {
	fmt.Println("building table")
	panic("table cannot be built")
}

func init() { fmt.Println("init must not run") }

func main() { fmt.Println("main must not run", first, len(table)) }
