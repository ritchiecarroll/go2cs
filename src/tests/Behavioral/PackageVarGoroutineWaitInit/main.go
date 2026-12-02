// Package-variable initialization guard: an initializer that starts a goroutine reading another
// package variable and waits for its answer.
//
// Go runs the initializer, the goroutine reads limit and answers, and main prints. A C# static
// field initializer runs inside the class's type initializer, where the goroutine's read of a
// static waits for that initializer to finish, so the program would never return.
package main

import "fmt"

var limit = 3

var ready = start()

func start() bool {
	done := make(chan int)
	go func() { done <- limit * 2 }()
	fmt.Println("got", <-done)
	return true
}

func main() { fmt.Println("main", ready) }
