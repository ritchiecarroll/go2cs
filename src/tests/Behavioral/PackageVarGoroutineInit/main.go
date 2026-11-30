// Package-variable initialization guard: an initializer that starts a goroutine.
//
// The goroutine reads only its own arguments, never this package, and the initializer
// waits for its answer. Go runs this before init and main.
package main

import "fmt"

var answer = compute(6, 7)

func compute(a, b int) int {
	done := make(chan int)
	go func(x, y int) { done <- x * y }(a, b)
	v := <-done
	fmt.Println("init var answer", v)
	return v
}

func init() { fmt.Println("init") }

func main() { fmt.Println("main", answer) }
