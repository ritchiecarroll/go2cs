package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	in := make(chan int)
	for i := 0; i < 400; i++ {
		wg.Add(1)
		go func() { <-in; wg.Done() }()
	}
	for i := 0; i < 400; i++ {
		in <- i
	}
	wg.Wait()
	fmt.Println("done")
}
