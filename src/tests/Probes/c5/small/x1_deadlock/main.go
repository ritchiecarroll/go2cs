package main

import "fmt"

func main() {
	c := make(chan int)
	for i := 0; i < 3; i++ {
		go func() { c <- <-c }()
	}
	fmt.Println("waiting")
	<-c
}
