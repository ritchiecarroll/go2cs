package main

import "fmt"

func seq(yield func(int) bool) { yield(1) }

type T struct{ n int }

func (t T) all(yield func(int) bool) { yield(t.n) }

func seq2(yield func(int, string) bool) { yield(1, "a") }
func seq0(yield func() bool)            { _ = yield() && yield() }

func main() {
	n := 0
	for range seq {
		n++
	}
	for range seq0 {
		n++
	}
	for range seq2 {
		n++
	}
	for range (T{3}).all {
		n++
	}
	for x := range seq {
		n += x
	}
	for _ = range seq {
		n++
	}
	f := seq
	for range f {
		n++
	}
	fmt.Println(n)
}
