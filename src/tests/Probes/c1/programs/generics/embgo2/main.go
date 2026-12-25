package main

import "fmt"

var c = make(chan string, 4)

type a[V any] struct{ v V }

func (r *a[V]) get() [2]V {
	c <- "a"
	return [2]V{r.v}
}

type o struct {
	n int
	a[int]
}

func main() {
	x := o{9, a[int]{1}}
	go x.get()
	fmt.Println(<-c)
}
