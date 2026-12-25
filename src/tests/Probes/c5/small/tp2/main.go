package main

import (
	"fmt"
	"sync"
)

func drain[E any](c chan E, f func(E)) {
	for v := range c {
		f(v)
	}
}

func main() {
	var wg sync.WaitGroup
	in := make(chan int)
	for i := 0; i < 400; i++ {
		wg.Add(1)
		go func() { drain(in, func(int) {}); wg.Done() }()
	}
	for i := 0; i < 2000; i++ {
		in <- i
	}
	close(in)
	wg.Wait()
	fmt.Println("done")
}
