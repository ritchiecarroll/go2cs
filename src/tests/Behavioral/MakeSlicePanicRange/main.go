package main

import "fmt"

// Locks in Go's recoverable makeslice panics for `make([]T, len[, cap])`: a negative or
// over-allocatable length/capacity panics "runtime error: makeslice: len/cap out of range",
// which recover() must observe. The golib slice length constructor previously raised
// ArgumentOutOfRangeException / OverflowException — unrecoverable .NET exceptions that killed
// the process instead of reaching the deferred recover (strings/bytes TestRepeatCatchesOverflow
// died this way through internal/bytealg.MakeNoZero, the same validation class).

//go:noinline
func tryMake(length, capacity int) (r any) {
	defer func() {
		r = recover()
	}()

	var b []byte

	if capacity < 0 {
		b = make([]byte, length)
	} else {
		b = make([]byte, length, capacity)
	}

	_ = b

	return nil
}

type ints []int
type empty struct{}

// The capacity as written, whatever it is: Go panics "cap out of range" for one below the length, zero and
// negative ones included, and refuses a bad length first. The constructor took any smaller capacity for the length.
func tryCap(name string, f func() (int, int)) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, r)
		}
	}()
	l, c := f()
	fmt.Println(name, l, c)
}

func capacities() {
	for _, p := range [][2]int{{5, 3}, {5, 0}, {5, -1}, {5, -7}, {0, -1}, {-1, -1}, {-1, 2}, {5, 5}, {5, 6}, {0, 0}, {1 << 33, 2}, {1 << 33, -1}} {
		l, c := p[0], p[1]
		tryCap(fmt.Sprint("ints ", l, " ", c), func() (int, int) { s := make([]int, l, c); return len(s), cap(s) })
		tryCap(fmt.Sprint("empty ", l, " ", c), func() (int, int) { s := make([]empty, l, c); return len(s), cap(s) })
		tryCap(fmt.Sprint("arrays ", l, " ", c), func() (int, int) { s := make([][2]int, l, c); return len(s), cap(s) })
		tryCap(fmt.Sprint("named ", l, " ", c), func() (int, int) { s := make(ints, l, c); return len(s), cap(s) })
	}

	l, c := 3, 1
	tryCap("append", func() (int, int) { s := append([]int{1}, make([]int, l, c)...); return len(s), l })
	tryCap("generic", func() (int, int) { s := makeOf[ints](l, c); return len(s), cap(s) })
	tryCap("generic in range", func() (int, int) { s := makeOf[[]string](c, l); return len(s), cap(s) })
	tryCap("generic big", func() (int, int) { s := makeOf[ints](1<<33, l); return len(s), cap(s) })
	for _, c := range []int{-1, -2, 2} {
		tryCap(fmt.Sprint("generic cap ", c), func() (int, int) { s := makeOf[ints](5, c); return len(s), cap(s) })
		tryCap(fmt.Sprint("generic []int cap ", c), func() (int, int) { s := makeOf[[]int](5, c); return len(s), cap(s) })
		tryCap(fmt.Sprint("generic empty cap ", c), func() (int, int) { s := makeOf[[]int](0, c); return len(s), cap(s) })
		tryCap(fmt.Sprint("generic len -1 cap ", c), func() (int, int) { s := makeOf[[]int](-1, c); return len(s), cap(s) })
	}
	for _, c := range []int{-1, 5, 6} {
		tryCap(fmt.Sprint("generic arrays 5 ", c), func() (int, int) { s := makeOf[[][2]int](5, c); return len(s), cap(s) })
		tryCap(fmt.Sprint("generic int64 0 ", c), func() (int, int) { s := makeOf64[ints](0, int64(c)); return len(s), cap(s) })
	}
	tryCap("generic len and a constant", func() (int, int) { s := makeSum(ints{}); return len(s), cap(s) })
	tryCap("generic no cap", func() (int, int) { s := makeLen[ints](l); return len(s), cap(s) })
}

func makeOf[S ~[]E, E any](l, c int) S { return make(S, l, c) }
func makeLen[S ~[]E, E any](l int) S   { return make(S, l) }

func makeOf64[S ~[]E, E any, I ~int64](l int, c I) S { return make(S, l, c) }
func makeSum[S ~[]E, E any](s S) S                   { return make(S, 0, len(s)+-1) }

func main() {
	fmt.Println(tryMake(4, -1))       // in range: no panic
	fmt.Println(tryMake(0, -1))       // zero length: no panic
	fmt.Println(tryMake(-1, -1))      // negative length
	fmt.Println(tryMake(1<<62, -1))   // over-allocatable length (64-bit)
	fmt.Println(tryMake(1, 1<<62))    // over-allocatable capacity (64-bit)
	capacities()
}
