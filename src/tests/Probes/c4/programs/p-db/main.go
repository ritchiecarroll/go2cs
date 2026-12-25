package main

import "fmt"

func main() {
	defer func() int {
		fmt.Println("deferred")
		return 1
	}()
	done := make(chan bool)
	go func() (int, error) { done <- true; return 1, nil }()
	fmt.Println("main", <-done)
}
