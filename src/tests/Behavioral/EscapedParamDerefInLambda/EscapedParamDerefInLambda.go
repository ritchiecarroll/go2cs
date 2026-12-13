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

// A parameter that shadows a package its own type names (testing/quick's `rand *rand.Rand`) is renamed, so its
// box is too: the literal must name the renamed box.
func drawLater(rand *rand.Rand) func() int {
	return func() int {
		r := *rand
		return r.Intn(1)
	}
}

// The same through an erased pointer-core type parameter: its box is declared under the Go name too.
func setRandLater[P *rand.Rand](rand P) func() int {
	return func() int {
		r := *rand
		return r.Intn(1)
	}
}

func main() {
	var nums []int
	appendLater(&nums, 1)()
	appendNowAndLater(&nums, 2)()
	wrapper(&nums, 3)()()
	fmt.Println(nums, lengthLater(&nums)())

	fmt.Println(drawLater(rand.New(rand.NewSource(1)))(), lengthLater(&nums)() == 4)
	fmt.Println(setRandLater(rand.New(rand.NewSource(2)))() + 5)
}
