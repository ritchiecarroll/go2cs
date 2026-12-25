package main

import "fmt"

// Positive control: documented to differ by default (KnownIssues, cap after append to a non-escaping slice).
func main() {
	var x []int64
	x = append(x, 1)
	fmt.Println(len(x), cap(x))
}
