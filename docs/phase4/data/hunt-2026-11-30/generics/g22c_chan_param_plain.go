package main

import "fmt"

func Send[E any](c chan<- E, v E) { c <- v }
func Recv[E any](c <-chan E) E    { return <-c }

type Pipe chan int

func main() {
	c := make(Pipe, 1)
	Send(c, 7)
	fmt.Println(Recv(c))
}
