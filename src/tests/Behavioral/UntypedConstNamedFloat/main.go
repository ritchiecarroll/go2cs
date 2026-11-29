package main

import "fmt"

// Limit is a named float64, as golang.org/x/time/rate's Limit is.
type Limit float64

// ratio is a named float32.
type ratio float32

// Count is a named int: the near miss, which already converts.
type Count int

const pkgRate = 3

func newLimiter(r Limit, b int) string { return fmt.Sprintf("limit=%v burst=%d", r, b) }

func shrink(r ratio) ratio { return r / 4 }

func scale(c Count) Count { return c * 2 }

func both(r Limit, c Count) string { return fmt.Sprintf("%v/%d", r, c) }

func every() Limit {
	const tick = 25
	return tick
}

func main() {
	// A function-local untyped const block, as in rate_test's TestSimultaneousRequests.
	const (
		limit = 1
		burst = 5
	)
	fmt.Println(newLimiter(limit, burst))

	const rate = 100
	fmt.Println(newLimiter(rate, 1))

	const half = 0.5
	fmt.Println(newLimiter(half, 2))

	const exp = 1e3
	fmt.Println(newLimiter(exp, 3))

	const third = 1
	fmt.Println(shrink(third))

	const quarter = 0.25
	fmt.Println(shrink(quarter))

	fmt.Println(newLimiter(pkgRate, 4))

	fmt.Println(every())

	var l Limit = limit
	l += rate
	fmt.Println(l, l == rate+limit)

	// The near miss: the same shape at a named int converts at master.
	const n = 7
	fmt.Println(scale(n))
	fmt.Println(both(limit, burst))
}
