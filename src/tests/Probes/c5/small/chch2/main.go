package main

import "fmt"

type q1 chan int
type q2 q1
type p1 *int

func main() {
	c := make(chan int)
	q := q2(c)
	d := make(chan int)
	fmt.Println(q == c, c == q, q == d, q != d)
}
