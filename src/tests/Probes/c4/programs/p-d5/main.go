package main

import "fmt"

func main() {
	defer func() { fmt.Println("d") }()
	done := make(chan bool)
	go func() { done <- true }()
	fmt.Println("m", <-done)
}
