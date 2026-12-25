package main

import (
	"fmt"
)

type C chan int
type D C

func main() {
	c := make(C, 1)
	c <- 1
	d := D(c)
	fmt.Println(<-d)
	func(x chan int) { x <- 2 }(d)
	fmt.Println(<-c)
}
