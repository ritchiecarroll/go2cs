//go:build go1.21

package main

import "fmt"

// A file of Go before 1.22 has one variable for every pass of a range, and each pass writes it.
func init() {
	ready, done, out := make(chan bool), make(chan int), make(chan string)

	for _, each := range []int{1, 2} {
		if each == 1 {
			go func() { ready <- true; out <- fmt.Sprint(each, " ", <-done) }()
			<-ready
		} else {
			done <- 3
			fmt.Println("one variable for the loop", <-out)
		}
	}
}
