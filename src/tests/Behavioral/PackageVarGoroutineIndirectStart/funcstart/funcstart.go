// Package funcstart starts its goroutine through a func variable.
package funcstart

var base = 3

func start() int {
	c := make(chan int)
	go func() { c <- base * 2 }()
	return <-c
}

var f = start

// Answer waits for the goroutine.
var Answer = f()
