package main

import "fmt"

func gc3[E any](c chan<- E, v E) { c <- v }

type C chan any
type G[T any] chan T

func main() {
	b := make(chan any, 9)
	s := (chan any)(b)
	gc3(s, 78)
	c := make(C, 9)
	gc3(c, 78)
	gc3(c, "y")
	gc3(c, any("z"))
	g := make(G[any], 9)
	gc3(g, 78)
	gc3(g, true)
	fmt.Println(<-b, <-c, <-c, <-c, <-g, <-g)
}
