package main

import "fmt"

type a[V any] struct{ v V }

func (r *a[V]) get(c chan V) V {
	c <- r.v
	return r.v
}

type o struct {
	n int
	a[int]
}

func main() {
	x := o{9, a[int]{1}}
	c := make(chan int)
	go x.get(c)
	fmt.Println(<-c)
}
