// RangeFuncFrameNames: the body of a range-over-func loop runs as a function of its own, and the converted program
// names that function as Go does. Go 1.23 and later name a loop body for the function that holds the loop: f-range1
// for the first loop in f, and the loops of one function are numbered in source order whether they nest or not, so
// a loop in that first body is f-range2. A function literal is still numbered by the function it is declared in,
// wherever in that function it stands, so a literal inside a loop body is f.funcN, and a loop inside a literal is
// f.funcN-range1. Each line prints the name the frame reports, read with runtime.Caller and runtime.FuncForPC from
// inside that frame.
//
// Every enclosing function here is //go:noinline, so Go's names are the declared ones (an inlined function renames
// the literals declared in it). Most loops are converted to a direct call of the iterator. A loop the converter keeps
// on a coroutine (a defer in its body, a body that can block, a recover, a literal as its range expression) runs its
// body in the enclosing method, and is named from the position record: keptFirst, keptOuter, keptNested, a method, a
// literal and a loop body each hold one. The function's own frame, before, between and after such loops, keeps the
// function's name. A range over an int, a slice or a channel has no body function and no number, so the loop after
// one in otherRanges is still the first.
package main

import (
	"fmt"
	"iter"
	"runtime"
)

//go:noinline
func count(n int) iter.Seq[int] {
	// Returned by name, so a loop over a call of it stays a lowered loop, which this program tests.
	walk := func(yield func(int) bool) {
		for i := range n {
			if !yield(i) {
				return
			}
		}
	}
	return walk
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
	fmt.Println("before the kept loop:", here())
	for range count(1) {
		fmt.Println("kept loop with a defer:", here())
		defer fmt.Println("a defer's argument in it:", here())
		defer func() {
			fmt.Println("its deferred literal:", here())
		}()
		call(func() {
			fmt.Println("literal in the kept loop:", here())
		})
	}
	fmt.Println("between the loops:", here())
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
		fmt.Println("after the inner loop, in the kept loop:", here())
	}
}

//go:noinline
func keptNested() {
	for range count(1) {
		defer noop()
		for range count(1) {
			fmt.Println("kept loop in a kept loop:", here())
			defer noop()
		}
		fmt.Println("the outer kept loop again:", here())
	}
}

//go:noinline
func keptInside() {
	call(func() {
		for range count(1) {
			fmt.Println("kept loop in a literal:", here())
			defer noop()
		}
		fmt.Println("the literal:", here())
	})
	for range count(1) {
		fmt.Println("lowered loop:", here())
		for range func(yield func(int) bool) { yield(1) } {
			fmt.Println("kept loop in a lowered one:", here())
		}
		fmt.Println("the lowered loop again:", here())
	}
}

//go:noinline
func (w *walker) keep() {
	for range count(1) {
		fmt.Println("kept loop in a method:", here())
		defer noop()
	}
}

//go:noinline
func keptRecover() {
	for range count(1) {
		fmt.Println("kept loop with a recover:", here(), recover())
	}
}

//go:noinline
func keptBlocks(ch chan int) {
	for range count(1) {
		ch <- 1
		fmt.Println("kept loop that can block:", here(), <-ch)
	}
}

//go:noinline
func generic[T any](v T) {
	for range count(1) {
		fmt.Println("kept loop in a generic function:", here(), v)
		defer noop()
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
	keptNested()
	keptInside()
	(&walker{}).keep()
	keptRecover()
	keptBlocks(make(chan int, 1))
	generic(7)
	otherRanges()
}
