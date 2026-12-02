package main

import "fmt"

func genericLoop[T ~[2]int](start T) []func() T {
	var fs []func() T
	for a := start; a[0] < 3; a[0]++ {
		fs = append(fs, func() T { return a })
		a[1] += 10
	}
	return fs
}

func plainLoop(start [2]int) []func() [2]int {
	var fs []func() [2]int
	for a := start; a[0] < 3; a[0]++ {
		fs = append(fs, func() [2]int { return a })
		a[1] += 10
	}
	return fs
}

type pair[T any] struct{ t T }

func structLoop[T any](start pair[T], step func(*T)) []func() T {
	var fs []func() T
	for a, i := start, 0; i < 3; i++ {
		fs = append(fs, func() T { return a.t })
		step(&a.t)
	}
	return fs
}

func noCapture[T ~[2]int](start T) T {
	var last T
	for a := start; a[0] < 3; a[0]++ {
		a[1] += 10
		last = a
	}
	return last
}

func bindIndex[T ~[2]int](x any) {
	switch v := x.(type) {
	case T:
		v[0] = 9
		fmt.Println("bind index", v, x)
	}
}

func plainIndex(x any) {
	switch v := x.(type) {
	case [2]int:
		v[0] = 9
		fmt.Println("plain index", v, x)
	}
}

func main() {
	s := [2]int{0, 5}
	for _, f := range genericLoop(s) {
		fmt.Println("generic loop", f())
	}
	for _, f := range plainLoop(s) {
		fmt.Println("plain loop", f())
	}
	for _, f := range structLoop(pair[[2]int]{s}, func(p *[2]int) { p[1] += 10 }) {
		fmt.Println("struct loop", f())
	}
	fmt.Println("no capture", noCapture(s), s)
	bindIndex[[2]int]([2]int{1, 2})
	plainIndex([2]int{1, 2})
}
