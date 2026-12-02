// Package-variable initialization guard: the flag idiom.
//
// Go initializes every package variable before init and main, so a flag declared by a
// package-level `flag.Bool` is registered before main parses the command line. The parse
// below is handed its arguments directly, so the program needs none from the harness.
package main

import (
	"flag"
	"fmt"
)

var verbose = flag.Bool("v", false, "verbose output")
var level = flag.Int("level", 1, "detail level")

func main() {
	err := flag.CommandLine.Parse([]string{"-v", "-level", "3"})
	fmt.Println("parse error:", err)
	fmt.Println("verbose:", *verbose, "level:", *level)
}
