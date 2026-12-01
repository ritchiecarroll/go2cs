package main

import "fmt"

var limit = 3

func helper() int { return limit * 2 }

func init() {
	done := make(chan int)
	go func() { done <- helper() }()
	fmt.Println("got", <-done)
}

func main() { fmt.Println("main") }
