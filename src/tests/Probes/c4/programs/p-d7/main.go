package main

import "fmt"

func main() {
	done := make(chan bool)
	go func(s string) int { done <- true; return len(s) }("d")
	fmt.Println("m", <-done)
}
