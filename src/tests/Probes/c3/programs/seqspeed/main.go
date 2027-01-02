package main

import (
	"fmt"
	"iter"
	"time"
)

func plain(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			if !yield(i) {
				return
			}
		}
	}
}

// the key is a view of the bytes, which may not live across a yield
func keyed(words [][]byte, n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			s := string(words[i%len(words)])
			if s == "skip" {
				continue
			}
			if !yield(i + len(s)) {
				return
			}
		}
	}
}

// the variable is captured by a func literal and written by it
func counted(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		c := 0
		add := func(k int) { c += k }
		for i := range n {
			add(i)
			if !yield(c) {
				return
			}
		}
	}
}

func run(name string, n int, f func() int) {
	f()
	t := time.Now()
	r := f()
	fmt.Printf("%s %d %.1f ns\n", name, r, float64(time.Since(t).Nanoseconds())/float64(n))
}

func main() {
	words := [][]byte{[]byte("ab"), []byte("skip"), []byte("cde")}
	const n = 300000
	for range 3 {
		run("plain", n, func() (t int) {
			for x := range plain(n) {
				t += x
			}
			return
		})
		run("keyed", n, func() (t int) {
			for x := range keyed(words, n) {
				t += x
			}
			return
		})
		run("counted", n, func() (t int) {
			for x := range counted(n) {
				t ^= x
			}
			return
		})
	}
}
