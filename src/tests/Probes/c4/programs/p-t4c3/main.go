package main

import "fmt"

type C chan int
type C3 C

func main() {
	c := make(C3, 2)
	c <- 1
	fmt.Println(len(c), cap(c), <-c)
}
