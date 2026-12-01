// Command maininittesthost is the converted-test host fixture for a package main: Go runs the program's
// package initialization (lib's init, then main's), then the test files' init functions, before the
// first test, with no call to main.
package main

import (
	"fmt"

	"maininittesthost/lib"
)

var mode string

func init() { mode = "ready" }

// Mode reports the initialization the process saw.
func Mode() string { return mode + lib.Name }

func main() { fmt.Println(Mode()) }
