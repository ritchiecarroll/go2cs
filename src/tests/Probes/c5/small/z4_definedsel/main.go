package main

import (
	"fmt"
	"sync"
	"time"
)

type q chan int

func main() {
	var wg sync.WaitGroup
	s, t := make(q), make(chan int)
	for range 400 {
		wg.Add(1)
		go func() { select { case <-s: case <-t: }; wg.Done() }()
	}
	time.Sleep(200 * time.Millisecond)
	close(s)
	wg.Wait()
	fmt.Println("done")
}
