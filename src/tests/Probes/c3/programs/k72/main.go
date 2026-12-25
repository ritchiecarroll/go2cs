package main

import (
	"fmt"
	"os"
	"time"
)

func a() any { return struct{ X, Y int }{1, 2} }
func b() any { return struct{ X, Y int }{1, 2} }

type P struct{ X, Y int }
type Q struct{ X, Y int }

func c() any { return P{1, 2} }
func d() any { return Q{1, 2} }

//go:noinline
func eq(x, y any) bool { return x == y }

func bench(name string, x, y any) {
	n := 0
	best := 1e9
	const N = 1000000
	for r := 0; r < 15; r++ {
		t := time.Now()
		for i := 0; i < N; i++ {
			if eq(x, y) {
				n++
			}
		}
		if v := float64(time.Since(t).Nanoseconds()) / N; v < best {
			best = v
		}
	}
	fmt.Fprintf(os.Stderr, "%s %.1f|", name, best)
	fmt.Println(name, n)
}

func main() {
	bench("two-lifts", a(), b())
	bench("one-lift", a(), a())
	bench("P-Q", c(), d())
	bench("P-P", c(), c())
	bench("int-string", 1, "x")
	bench("int-P", 1, c())
}
