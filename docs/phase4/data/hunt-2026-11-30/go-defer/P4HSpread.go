package main

import "fmt"

func sum(c chan int, xs ...int) {
	t := 0
	for _, x := range xs {
		t += x
	}
	c <- t
}

func show(xs ...string) { fmt.Println("deferred", xs) }

func main() {
	c := make(chan int, 2)
	xs := []int{10, 20}
	go sum(c, xs...)
	fmt.Println(<-c)
	ss := []string{"a", "b"}
	defer show(ss...)
	go sum(c)
	fmt.Println(<-c)
}
