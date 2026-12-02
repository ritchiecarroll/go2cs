// Package-variable initialization guard: an init function that waits for a goroutine calling
// this package's functions.
//
// Go runs init on the main goroutine; the goroutine it starts calls square, a function of
// this package, and init waits for the answer. The converted program must not run init
// while it holds a lock the goroutine needs (the module initializer).
package main

import "fmt"

var base = 7

func square(n int) int { return n * n }

var result int

func init() {
	done := make(chan int)
	go func() { done <- square(base) }()
	result = <-done
	fmt.Println("init", result)
}

func main() { fmt.Println("main", result) }
