package main

import "fmt"

func main() {
	defer func() { func() (int, string) { fmt.Println("d"); return 1, "x" }() }()
	done := make(chan bool)
	go func() { func() int { done <- true; return 1 }() }()
	fmt.Println("m", <-done)
}
