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
		go func() { var c chan int = s; c <- 1; wg.Done() }()
	}
	time.Sleep(200 * time.Millisecond)
	for range 400 { <-s }
	wg.Wait()
	fmt.Println("done")
}
