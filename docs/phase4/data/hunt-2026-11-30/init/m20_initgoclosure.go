package main

import "fmt"

func init() {
	done := make(chan int)
	go func(x int) { done <- x * 2 }(21)
	fmt.Println("got", <-done)
}

func main() { fmt.Println("main") }
