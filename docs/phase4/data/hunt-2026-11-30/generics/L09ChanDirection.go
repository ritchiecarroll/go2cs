package main

import "fmt"

func Producer[T any](out chan<- T, vs ...T) {
	for _, v := range vs {
		out <- v
	}
	close(out)
}

func Consume[T any](in <-chan T) []T {
	var r []T
	for v := range in {
		r = append(r, v)
	}
	return r
}

func main() {
	c := make(chan string, 3)
	go Producer(c, "x", "y")
	fmt.Println(Consume(c))
	d := make(chan [2]int)
	go Producer(d, [2]int{1, 2})
	fmt.Println(Consume(d))
}
