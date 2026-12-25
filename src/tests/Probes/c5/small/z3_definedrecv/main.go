package main

import (
	"fmt"
	"sync"
	"time"
)

type q chan int

func main() {
	var wg sync.WaitGroup
	s := make(q)
	for range 400 {
		wg.Add(1)
		go func() { <-s; wg.Done() }()
	}
	time.Sleep(200 * time.Millisecond)
	close(s)
	wg.Wait()
	fmt.Println("done")
}
