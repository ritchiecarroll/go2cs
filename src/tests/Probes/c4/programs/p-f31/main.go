package main

import "fmt"

type feed chan int

func newOf[C ~chan E, E any]() C { return make(C) }

func main() {
	c := newOf[feed]()
	fmt.Println(c == nil)
	go func() { c <- 1 }()
	if c != nil {
		fmt.Println(<-c)
	}
}
