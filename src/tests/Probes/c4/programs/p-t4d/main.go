package main

import "fmt"

type C chan int
type D chan int

func main() {
	c := make(C, 2)
	d := D(c)
	d <- 1
	fmt.Println(len(c), <-c)
}
