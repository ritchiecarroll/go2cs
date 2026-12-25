package main

import (
	"fmt"
	"os"
	"time"
)

var n int

func note() { n++ }
func a(k int) {
	defer note()
	if k == 0 {
		panic("p")
	}
	a(k - 1)
}
func b(k int) {
	note()
	if k == 0 {
		panic("p")
	}
	b(k - 1)
}
func safe(f func(int), k int) { defer func() { recover() }(); f(k) }
func ok(k int) {
	defer note()
	if k > 0 {
		ok(k - 1)
	}
}

func main() {
	for _, t := range []struct {
		s    string
		f    func(int)
		k, r int
	}{{"crossing 1", a, 1, 20000}, {"crossing 4", a, 4, 20000}, {"crossing 32", a, 32, 3000}, {"plain 4", b, 4, 20000}, {"no panic 4", ok, 4, 3000000}} {
		best := time.Hour
		for range 3 {
			s := time.Now()
			for range t.r {
				safe(t.f, t.k)
			}
			best = min(best, time.Since(s)/time.Duration(t.r))
		}
		fmt.Fprintln(os.Stderr, t.s, best)
	}
}
