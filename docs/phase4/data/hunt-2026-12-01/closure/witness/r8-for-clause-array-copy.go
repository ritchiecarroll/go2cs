// R8: a for-clause variable holding an array is a fresh copy each iteration in Go 1.22+. When a closure captures it,
// the per-iteration copy shares the array storage with the next iteration's variable, so a write made later through
// one iteration's closure shows up in another iteration's variable.
package main

import "fmt"

func main() {
	var fs []func()
	for v, i := [3]int{1, 2, 3}, 0; i < 2; i++ {
		fs = append(fs, func() { v[1] += 5 })
		fs = append(fs, func() { fmt.Println("iteration", i, v) })
	}
	for _, f := range fs {
		f()
	}
	// Go: iteration 0 [1 7 3], then iteration 1 [1 7 3]: each iteration's closures share only their own v.
}
