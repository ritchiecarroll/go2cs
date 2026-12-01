package main

import "fmt"

func gen(n int) <-chan int {
	c := make(chan int)
	go func() {
		for i := 0; i < n; i++ {
			c <- i * i
		}
		close(c)
	}()
	return c
}

func main() {
	for v := range gen(4) {
		fmt.Print(v, " ")
	}
	fmt.Println()
	bc := make(chan string, 3)
	bc <- "a"
	bc <- "b"
	close(bc)
	for s := range bc {
		fmt.Print(s, " ")
	}
	fmt.Println()
	// break out of channel range, then drain the rest
	c := make(chan int, 5)
	for i := range 5 {
		c <- i
	}
	close(c)
	for v := range c {
		if v == 2 {
			break
		}
	}
	rest := 0
	for range c {
		rest++
	}
	fmt.Println("rest", rest)
	// receive from closed: zero, ok false
	v, ok := <-c
	fmt.Println(v, ok)
	// nil channel in select is never ready
	var nc chan int
	select {
	case <-nc:
		fmt.Println("never")
	default:
		fmt.Println("nil chan not ready")
	}
	// closing a closed channel panics
	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		close(c)
	}()
	// send on closed panics
	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		c <- 1
	}()
	// len/cap
	cc := make(chan int, 4)
	cc <- 1
	fmt.Println(len(cc), cap(cc))
}
