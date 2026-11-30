package main

import "fmt"

// This module's go.mod has no go line, which the go command reads as go 1.16: every loop has ONE
// variable per loop, so a closure or a stored address sees the variable's final value.
func main() {
	var fs []func() int
	for i := 0; i < 3; i++ {
		fs = append(fs, func() int { return i })
	}
	fmt.Println("three-clause closure:", fs[0](), fs[1](), fs[2]())

	var ps []*string
	for _, s := range []string{"a", "b", "c"} {
		ps = append(ps, &s)
	}
	fmt.Println("range address:", *ps[0], *ps[1], *ps[2])

	for i := 0; i < 3; i++ {
		defer func() { fmt.Println("deferred closure:", i) }()
	}
}
