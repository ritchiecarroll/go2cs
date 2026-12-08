package main

import (
	"fmt"
	"math/rand"
)

// A pointer parameter whose Go name the converter escapes (`slice` is a golib name, so it renders `Δslice`)
// and that a func literal dereferences: the literal must name the parameter's box, whatever its value alias
// is called.

// The parameter is reached only inside the literal (no value alias outside it).
func appendLater(slice *[]int, v int) func() {
	return func() { *slice = append(*slice, v) }
}

// The parameter is also dereferenced outside the literal (a live value alias).
func appendNowAndLater(slice *[]int, v int) func() {
	*slice = append(*slice, -v)
	return func() { *slice = append(*slice, v) }
}

// Two literals deep, the robfig/cron chain shape.
func wrapper(slice *[]int, v int) func() func() {
	return func() func() {
		return func() { *slice = append(*slice, v) }
	}
}

// Read only, inside the literal.
func lengthLater(slice *[]int) func() int {
	return func() int { return len(*slice) }
}

// A parameter that shadows an import of its file (testing/quick's `rand`) is renamed as well.
func bumpLater(rand *int) func() {
	return func() { *rand += 10 }
}

func main() {
	var nums []int
	appendLater(&nums, 1)()
	appendNowAndLater(&nums, 2)()
	wrapper(&nums, 3)()()
	fmt.Println(nums, lengthLater(&nums)())

	n := 5
	bumpLater(&n)()
	fmt.Println(n, rand.New(rand.NewSource(1)).Intn(1) == 0)
}
