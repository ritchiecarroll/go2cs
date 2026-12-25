package main

import "fmt"

func main() {
	f := func() (int, string) { fmt.Println("d"); return 1, "x" }
	defer f()
	done := make(chan bool)
	g := func() int { done <- true; return 1 }
	go g()
	fmt.Println("m", <-done)
}
