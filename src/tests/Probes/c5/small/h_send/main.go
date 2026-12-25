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
		go func() { in <- 1; wg.Done() }()
	}
	for i := 0; i < 400; i++ {
		<-in
	}
	wg.Wait()
	fmt.Println("done")
}
