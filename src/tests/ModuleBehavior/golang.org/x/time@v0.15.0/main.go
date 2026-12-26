// The sample program for golang.org/x/time v0.15.0: rate's token bucket at stated times, so nothing waits.
package main

import (
	"fmt"
	"time"

	"golang.org/x/time/rate"
)

func main() {
	start := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	l := rate.NewLimiter(rate.Every(100*time.Millisecond), 3)
	for _, ms := range []int{0, 0, 0, 0, 100, 150, 450} {
		at := start.Add(time.Duration(ms) * time.Millisecond)
		fmt.Println(ms, l.AllowN(at, 1), l.TokensAt(at))
	}
	r := l.ReserveN(start.Add(500*time.Millisecond), 3)
	fmt.Println(r.OK(), r.DelayFrom(start.Add(500*time.Millisecond)), l.Limit(), l.Burst())
}
