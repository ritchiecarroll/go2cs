//go:build go1.22

package main

import "fmt"

// This file's build line raises its language version to go1.22, so its loops keep one variable
// per iteration even though the module says go 1.21.
func perIterationFile() {
	var fs []func() int
	for i := 0; i < 3; i++ {
		fs = append(fs, func() int { return i })
	}
	var ps []*int
	for _, v := range []int{7, 8, 9} {
		ps = append(ps, &v)
	}
	fmt.Println("go1.22 file:", fs[0](), fs[1](), fs[2](), *ps[0], *ps[1], *ps[2], ps[0] == ps[2])

	// A range that assigns existing variables, over a channel and over an integer.
	ch := make(chan int, 2)
	ch <- 4
	ch <- 5
	close(ch)
	var x int
	for x = range ch {
	}
	var n int
	for n = range 3 {
	}
	fmt.Println("go1.22 file, assigning range:", x, n)
}
