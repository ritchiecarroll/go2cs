package main

import "fmt"

type E struct{}

func (*E) Error() string { return "e" }
func main() {
	ch := make(chan *E, 1)
	ch <- &E{}
	var err error
	select {
	case err = <-ch:
		fmt.Println(err)
	}
	c2 := make(chan int, 1)
	c2 <- 4
	var a any
	select {
	case a = <-c2:
		fmt.Println(a)
	}
}
