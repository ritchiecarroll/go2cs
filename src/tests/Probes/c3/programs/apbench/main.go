package main

import (
	"fmt"
	"os"
	"time"
)

type point struct{ x, y int }
type holder struct {
	a [2]int
	n int
}

func grow[T any](n, reps int, v T) time.Duration {
	best := time.Duration(1 << 62)
	for r := 0; r < 25; r++ {
		start := time.Now()
		for k := 0; k < reps; k++ {
			var s []T
			for i := 0; i < n; i++ {
				s = append(s, v)
			}
		}
		if d := time.Since(start); d < best {
			best = d
		}
	}
	return best
}

func ints(n, reps int) (best time.Duration) {
	best = 1 << 62
	for r := 0; r < 25; r++ {
		start := time.Now()
		for k := 0; k < reps; k++ {
			var s []int
			for i := 0; i < n; i++ {
				s = append(s, i)
			}
		}
		if d := time.Since(start); d < best {
			best = d
		}
	}
	return
}

func pairs(n, reps int) (best time.Duration) {
	best = 1 << 62
	for r := 0; r < 25; r++ {
		start := time.Now()
		for k := 0; k < reps; k++ {
			var s [][2]int
			for i := 0; i < n; i++ {
				s = append(s, [2]int{i, i})
			}
		}
		if d := time.Since(start); d < best {
			best = d
		}
	}
	return
}

func pairsPresized(n, reps int) (best time.Duration) {
	best = 1 << 62
	s := make([][2]int, 0, n)
	for r := 0; r < 25; r++ {
		start := time.Now()
		for k := 0; k < reps; k++ {
			s = s[:0]
			for i := 0; i < n; i++ {
				s = append(s, [2]int{i, i})
			}
		}
		if d := time.Since(start); d < best {
			best = d
		}
	}
	return
}

func main() {
	x := 7
	show := func(name string, n, reps int, d time.Duration) {
		fmt.Fprintf(os.Stderr, "%-22s n=%-7d %8.2f ns/append\n", name, n, float64(d.Nanoseconds())/float64(n*reps))
	}
	for _, c := range [][2]int{{10, 60000}, {1000, 600}, {100000, 5}} {
		n, reps := c[0], c[1]
		switch os.Args[1] {
		case "int":
			show("[]int", n, reps, ints(n, reps))
		case "string":
			show("[]string", n, reps, grow(n, reps, "a"))
		case "ptr":
			show("[]*int", n, reps, grow(n, reps, &x))
		case "point":
			show("[]point", n, reps, grow(n, reps, point{1, 2}))
		case "pair":
			show("[][2]int", n, reps, pairs(n, reps))
		case "presized":
			show("[][2]int presized", n, reps, pairsPresized(n, reps))
		case "holder":
			show("[]struct{[2]int;int}", n, reps, grow(n, reps, holder{n: 1}))
		}
	}
}
