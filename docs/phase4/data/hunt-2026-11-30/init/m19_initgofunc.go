package main

import "fmt"

func pure() int { return 42 }

func init() {
	done := make(chan int)
	go func() { done <- pure() }()
	fmt.Println("got", <-done)
}

func main() { fmt.Println("main") }
