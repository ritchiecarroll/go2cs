package main

import "fmt"

var c = make(chan string, 4)

type a[V any] struct{ v V }

func (r *a[V]) get(p V) {
	c <- "a"
}

type o struct {
	n int
	a[int]
}

func main() {
	x := o{9, a[int]{1}}
	go x.get(2)
	fmt.Println(<-c)
}
