package main

import "fmt"

type feed[T any] chan [2]T

func main() {
	c := make(feed[int])
	close(c)
	v := <-c
	fmt.Println(v, len(v), v == [2]int{})
	v[1] = 5
	fmt.Println(v)
}
