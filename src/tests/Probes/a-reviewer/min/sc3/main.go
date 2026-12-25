package main

import "fmt"

func main() {
	s := "outer"
	ch := make(chan int, 1)
	select {
	case s := <-ch:
		fmt.Println(s)
	default:
		s = "set in default"
	}
	fmt.Println(s)
}
