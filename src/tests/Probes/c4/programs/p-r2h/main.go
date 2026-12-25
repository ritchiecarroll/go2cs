package main

import "fmt"

type feed chan int

func newOf[C ~chan E, E any]() C       { return make(C) }
func newBuf[C ~chan E, E any](n int) C { return make(C, n) }

func main() {
	a := newBuf[feed](1)
	a <- 1
	fmt.Println(<-a)
	k := newOf[feed]()
	fmt.Println(k == nil)
	close(k)
	fmt.Println(<-k)
	p := newOf[chan int]()
	fmt.Println(p == nil)
}
