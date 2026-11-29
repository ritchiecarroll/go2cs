// RangeFuncFrameNames: the body of a range-over-func loop runs as a function of its own, and the converted program
// names that function as Go does. Go 1.23 and later name a loop body for the function that holds the loop: f-range1
// for the first loop in f, and the loops of one function are numbered in source order whether they nest or not, so
// a loop in that first body is f-range2. A function literal is still numbered by the function it is declared in,
// wherever in that function it stands, so a literal inside a loop body is f.funcN, and a loop inside a literal is
// f.funcN-range1. Each line prints the name the frame reports, read with runtime.Caller and runtime.FuncForPC from
// inside that frame.
//
// Every enclosing function here is //go:noinline, so Go's names are the declared ones (an inlined function renames
// the literals declared in it). Every loop here is one the converter writes as a direct call of the iterator; a loop
// it keeps on a coroutine runs its body in the enclosing frame, so it would not report a loop body's name.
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

func main() {
	f()
	(&walker{}).walk()
}
