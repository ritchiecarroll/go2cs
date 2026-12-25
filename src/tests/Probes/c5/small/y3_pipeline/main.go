package main

import (
	"fmt"
	"sync"
	"time"
)

func with(s chan int, f func()) { s <- 1; f(); <-s }

func main() {
	s := make(chan int, 1)
	var wg sync.WaitGroup
	for range 200 {
		wg.Go(func() { with(s, func() { time.Sleep(time.Millisecond) }) })
	}
	wg.Wait()
	fmt.Println("done")
}
