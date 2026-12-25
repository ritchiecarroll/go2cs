package main

import "fmt"

func main() {
	done := make(chan bool)
	go func() int { done <- true; return 1 }()
	fmt.Println("m", <-done)
}
