package main

import "fmt"

type feed chan int
type feed2 feed

func main() {
	c := make(feed2, 1)
	c <- 1
	fmt.Println(<-c, len(c), cap(c))
}
