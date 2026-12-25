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
		go func() {
			for {
				_, ok := <-in
				if !ok {
					break
				}
			}
			wg.Done()
		}()
	}
	for i := 0; i < 2000; i++ {
		in <- i
	}
	close(in)
	wg.Wait()
	fmt.Println("done")
}
