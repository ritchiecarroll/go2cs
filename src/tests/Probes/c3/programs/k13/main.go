package main

import "fmt"

type T struct{ n int }

func seq(yield func(int) bool)             { _ = yield(6) && yield(7) }

func main() {
	var x int
	for x = range seq {
	}
	fmt.Println(x)
	for x = range seq {
		defer fmt.Println("deferred", x)
	}
	fmt.Println(x)
	t := &T{}
	for t.n = range seq {
	}
	fmt.Println(t.n)
	for t.n = range seq {
		defer fmt.Println("deferred", t.n)
	}
	fmt.Println(t.n)
}
