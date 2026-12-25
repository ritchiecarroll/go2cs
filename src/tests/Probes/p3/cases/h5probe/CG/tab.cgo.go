// A Go file whose name ends in .cgo.go, in a package with no C.
package main

var rows = []string{"a", "b"}

func table() int { return len(rows) }
