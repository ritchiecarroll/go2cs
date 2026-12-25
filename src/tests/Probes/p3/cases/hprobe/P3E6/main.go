// Review probe: the cost of make([]V, n) for an ordinary type once the function carries the companion.
package main

import (
	"fmt"
	"time"
)

func fill[V any](n int) []V { return make([]V, n) }

func main() {
	fmt.Println(len(fill[[2]int](1)[0]))
	best := time.Duration(1 << 62)
	total := 0
	for round := 0; round < 5; round++ {
		start := time.Now()
		for i := 0; i < 20; i++ {
			total += len(fill[int](1000000))
		}
		if d := time.Since(start); d < best {
			best = d
		}
	}
	fmt.Println("total", total)
	fmt.Println("elapsed_ms:", best.Milliseconds())
}
