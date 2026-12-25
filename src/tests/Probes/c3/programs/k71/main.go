package main

import (
	"fmt"
	"os"
	"time"
)

type P struct{ X, Y int }
type Q struct{ X, Y int }

//go:noinline
func eq(a, b any) bool { return a == b }

func bench(name string, a, b any) {
	n := 0
	const N = 5000000
	for r := 0; r < 3; r++ {
		t := time.Now()
		for i := 0; i < N; i++ {
			if eq(a, b) {
				n++
			}
		}
		if r == 2 {
			fmt.Fprintf(os.Stderr, "%s %.1f ns\n", name, float64(time.Since(t).Nanoseconds())/N)
		}
	}
	fmt.Println(name, n)
}

func main() {
	bench("int-string", 1, "x")
	bench("int-int", 1, 2)
	bench("P-Q", P{1, 2}, Q{1, 2})
	bench("P-P", P{1, 2}, P{1, 2})
	bench("anon-anon", mk(), struct{ X, Y int }{1, 2})
}
func mk() any { return struct{ X, Y int }{1, 2} }
