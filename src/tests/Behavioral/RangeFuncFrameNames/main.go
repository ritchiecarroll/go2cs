// RangeFuncFrameNames: the body of a range-over-func loop runs as a function of its own, and the converted program
// names that function as Go does. Go 1.23 and later name a loop body for the function that holds the loop: f-range1
// for the first loop in f, and the loops of one function are numbered in source order whether they nest or not, so
// a loop in that first body is f-range2. A function literal is still numbered by the function it is declared in,
// wherever in that function it stands, so a literal inside a loop body is f.funcN, and a loop inside a literal is
// f.funcN-range1. Each line prints the name the frame reports, read with runtime.Caller and runtime.FuncForPC from
// inside that frame.
//
// Every enclosing function here is //go:noinline, so Go's names are the declared ones (an inlined function renames
// the literals declared in it). Every loop that prints is one the converter writes as a direct call of the iterator;
// a loop it keeps on a coroutine runs its body in the enclosing frame, so it would not report a loop body's name. Go
// still numbers a kept loop's body, so keptFirst and keptOuter each hold one (a defer in its body keeps it), and the
// loop that prints after it, or inside it, takes the next number. A range over an int, a slice or a channel has no
// body function and no number, so the loop after one in otherRanges is still the first.
package main

import (
	"fmt"
	"iter"
	"runtime"
)

//go:noinline
func count(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			if !yield(i) {
				return
			}
		}
	}
}

//go:noinline
func here() string {
	pc, _, _, _ := runtime.Caller(1)
	return runtime.FuncForPC(pc).Name()
}

//go:noinline
func call(f func()) { f() }

//go:noinline
func noop() {}

type walker struct{ n int }

//go:noinline
func (w *walker) walk() {
	for range count(1) {
		fmt.Println("loop in a method:", here())
	}
}

//go:noinline
func f() {
	fmt.Println("the function:", here())
	call(func() {
		fmt.Println("literal before the loops:", here())
	})
	for range count(1) {
		fmt.Println("first loop:", here())
		for range count(1) {
			fmt.Println("loop in the first loop:", here())
			call(func() {
				fmt.Println("literal in the inner loop:", here())
			})
		}
		call(func() {
			fmt.Println("literal in the first loop:", here())
		})
	}
	for range count(1) {
		fmt.Println("second loop:", here())
	}
	call(func() {
		fmt.Println("literal after the loops:", here())
		for range count(1) {
			fmt.Println("loop in that literal:", here())
		}
	})
}

//go:noinline
func keptFirst() {
	for range count(1) {
		defer noop()
	}
	for range count(1) {
		fmt.Println("loop after a kept loop:", here())
	}
}

//go:noinline
func keptOuter() {
	for range count(1) {
		defer noop()
		for range count(1) {
			fmt.Println("loop in a kept loop:", here())
		}
	}
}

//go:noinline
func otherRanges() {
	for range 2 {
	}
	for range []int{1} {
	}
	ch := make(chan int)
	close(ch)
	for range ch {
	}
	for range count(1) {
		fmt.Println("loop after an int, a slice and a channel:", here())
	}
}

func main() {
	f()
	(&walker{}).walk()
	keptFirst()
	keptOuter()
	otherRanges()
}
