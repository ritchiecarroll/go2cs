package main

import "fmt"

func Drain[C ~chan E, E any](c C) []E {
	var r []E
	for v := range c {
		r = append(r, v)
	}
	return r
}

func Len[C ~chan E, E any](c C) int { return len(c) + cap(c) }

type Pipe chan int

func main() {
	c := make(Pipe, 3)
	c <- 1
	c <- 2
	fmt.Println(Len(c))
	close(c)
	fmt.Println(Drain(c))
}
