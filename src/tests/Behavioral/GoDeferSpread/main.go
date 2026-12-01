package main

import (
	"fmt"
	"strings"
)

// A go or defer statement whose call ends in a spread argument, `f(xs...)`, evaluates the slice at
// the statement and passes it to the variadic parameter when the call runs.

func sum(c chan int, label string, xs ...int) {
	t := 0
	for _, x := range xs {
		t += x
	}
	c <- t
	c <- len(xs)
	_ = label
}

func show(prefix string, ss ...string) {
	fmt.Println(prefix, len(ss), strings.Join(ss, ","))
}

func gshow[T any](prefix string, xs ...T) {
	fmt.Println(prefix, len(xs), xs)
}

type acc struct{ name string }

func (a acc) add(xs ...int) {
	t := 0
	for _, x := range xs {
		t += x
	}
	fmt.Println("value method", a.name, t)
}

func (a *acc) addp(xs ...int) {
	fmt.Println("pointer method", a.name, len(xs))
}

func goroutines() {
	c := make(chan int)
	xs := []int{10, 20, 30}
	go sum(c, "a", xs...)
	fmt.Println("go spread:", <-c, <-c)

	go sum(c, "b", nil...)
	fmt.Println("go nil spread:", <-c, <-c)

	var empty []int
	go sum(c, "c", empty...)
	fmt.Println("go empty spread:", <-c, <-c)

	// The slice header is read at the go statement: a write to an element before the goroutine reads
	// it could race, so the goroutine is released only after the reassignment, which it must not see.
	ys := []int{1, 2}
	start := make(chan struct{})
	done := make(chan struct{})
	go func(xs ...int) {
		<-start
		fmt.Println("go literal spread:", len(xs), xs)
		close(done)
	}(ys...)
	ys = append(ys, 3)
	close(start)
	<-done
	_ = ys
}

func deferred() {
	ss := []string{"a", "b"}
	defer show("defer spread:", ss...)
	defer show("defer nil spread:", nil...)

	// The slice is the one evaluated at the defer: a later element write shows, a reassignment does not.
	tt := []string{"x", "y"}
	defer show("defer element write shows:", tt...)
	tt[0] = "X"
	tt = append(tt, "z")

	ints := []int{4, 5}
	defer gshow("defer generic spread:", ints...)

	a := acc{name: "first"}
	defer a.add(ints...)
	a.name = "second"

	p := &acc{name: "ptr"}
	defer p.addp(ints...)

	f := show
	defer f("defer func value spread:", ss...)

	args := []any{"defer", "fmt", 1}
	defer fmt.Println(args...)

	defer func(xs ...int) {
		fmt.Println("defer literal spread:", xs)
	}(ints...)

	fmt.Println("deferred body done")
}

func main() {
	goroutines()
	deferred()
}
