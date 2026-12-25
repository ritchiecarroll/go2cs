package main

import "fmt"

// retry with goto, a closure per attempt
func retry() []func() string {
	var logs []func() string
	attempt := 0
again:
	id := fmt.Sprintf("try%d", attempt)
	logs = append(logs, func() string { return id })
	attempt++
	if attempt < 3 {
		goto again
	}
	return logs
}

// defers registered across goto
func defers() {
	i := 0
again:
	n := i
	defer func() { fmt.Print(n, " ") }()
	i++
	if i < 3 {
		goto again
	}
}

// goroutines started across goto
func gor() int {
	ch := make(chan int, 3)
	i := 0
again:
	v := i * i
	start := make(chan bool)
	go func() { <-start; ch <- v }()
	defer close(start)
	i++
	if i < 3 {
		goto again
	}
	return 0
}

// inside a loop body and with var, and pointer capture
func inner() {
	var fs []func() int
	for k := range 2 {
		j := 0
	next:
		var acc int
		acc += k*10 + j
		fs = append(fs, func() int { acc++; return acc })
		j++
		if j < 2 {
			goto next
		}
	}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	fmt.Println()
}

// a block scoped variable inside the goto range
func block() {
	var fs []func() int
	i := 0
again:
	{
		x := i
		fs = append(fs, func() int { return x })
	}
	i++
	if i < 3 {
		goto again
	}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	fmt.Println()
}

// struct value captured
func st() {
	type T struct{ n int }
	var ps []func() T
	i := 0
again:
	t := T{i}
	ps = append(ps, func() T { return t })
	if i++; i < 3 {
		goto again
	}
	for _, f := range ps {
		fmt.Print(f(), " ")
	}
	fmt.Println()
}

func main() {
	for _, f := range retry() {
		fmt.Print(f(), " ")
	}
	fmt.Println()
	defers()
	fmt.Println()
	inner()
	block()
	st()
	_ = gor
}
