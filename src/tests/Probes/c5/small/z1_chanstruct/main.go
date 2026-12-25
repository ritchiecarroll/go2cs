package main

import (
	"fmt"
	"sync"
	"time"
)



func main() {
	var wg sync.WaitGroup
	s := make(chan struct{})
	for range 400 {
		wg.Add(1)
		go func() { s <- struct{}{}; wg.Done() }()
	}
	time.Sleep(200 * time.Millisecond)
	for range 400 { <-s }
	wg.Wait()
	fmt.Println("done")
}
