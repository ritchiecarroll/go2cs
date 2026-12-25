package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	s := make(chan int)
	var wg sync.WaitGroup
	for range 400 {
		wg.Go(func() { defer func() { <-s }() })
	}
	time.Sleep(200 * time.Millisecond)
	for i := range 400 {
		s <- i
	}
	wg.Wait()
	fmt.Println("done")
}
