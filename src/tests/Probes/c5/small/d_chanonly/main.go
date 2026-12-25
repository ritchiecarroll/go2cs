package main

import (
	"fmt"
	"sync"
	"time"
)
var _ = time.Now

func work(in, out chan int) {
	for v := range in {
		out <- v
	}
}
func main() {
	var wg sync.WaitGroup
	in, out := make(chan int), make(chan int)
	for i := 0; i < 400; i++ {
		wg.Add(1)
		go func() { work(in, out); wg.Done() }()
	}
	go func() {
		for i := 0; i < 2000; i++ {
			in <- i
		}
		close(in)
	}()
	s := 0
	for i := 0; i < 2000; i++ {
		s += <-out
	}
	wg.Wait()
	fmt.Println(s)
}
