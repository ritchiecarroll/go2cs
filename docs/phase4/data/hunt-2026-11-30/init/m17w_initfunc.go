package main

import "fmt"

var limit = 3

var ready bool

func init() { ready = start() }

func start() bool {
	done := make(chan int)
	go func() { done <- limit * 2 }()
	fmt.Println("got", <-done)
	return true
}

func main() { fmt.Println("main", ready) }
