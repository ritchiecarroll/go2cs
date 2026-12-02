// Package-variable initialization guard: regexp patterns in package variables.
//
// A pattern that compiles builds a value nothing can watch being built, so the converter
// keeps word (word.go) as a field initializer. A pattern that does not compile panics, and
// Go panics after first has printed, so bad (zbad.go) keeps its place in Go's order: the
// program prints one line and exits 2 with Go's panic message.
package main

import "fmt"

var first = note(word.MatchString("aaa"))

func note(matched bool) bool {
	fmt.Println("init var first, matched:", matched)
	return matched
}

func main() { fmt.Println("main must not run", first, bad) }
