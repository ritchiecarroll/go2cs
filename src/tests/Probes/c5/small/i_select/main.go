package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	in, stop := make(chan int), make(chan int)
	for i := 0; i < 400; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-in:
				case <-stop:
					return
				}
			}
		}()
	}
	for i := 0; i < 2000; i++ {
		in <- i
	}
	close(stop)
	wg.Wait()
	fmt.Println("done")
}
