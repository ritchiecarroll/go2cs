// Package base initializes variables across two files, one reading the other.
package base

import "fmt"

// First reads Second, which is declared in the next file.
var First = Trace("base.First", Second+1)

// Trace prints name and returns v.
func Trace(name string, v int) int {
	fmt.Println("init var", name, v)
	return v
}

func init() { fmt.Println("init base a.go") }
