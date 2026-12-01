package main

import (
	"fmt"
	"iter"
	"runtime"
)

func seq(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 0; i < n; i++ {
			if !yield(i) {
				return
			}
		}
	}
}

// A loop whose body returns from a function with a result named _ is kept as a foreach, so
// runtime.Caller names the enclosing function where Go names outer-range1 (docs/KnownIssues.md).
func outer() (n int, _ error) {
	for x := range seq(3) {
		pc, _, _, _ := runtime.Caller(0)
		fmt.Println("caller:", runtime.FuncForPC(pc).Name())
		return x, nil
	}
	return -1, nil
}

func main() {
	n, err := outer()
	fmt.Println(n, err)
}
