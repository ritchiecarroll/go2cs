package main

import (
	"fmt"
	"sync"
	"time"
)

func w(c chan int, wg *sync.WaitGroup) { <-c; wg.Done() }

func main() {
	var wg sync.WaitGroup
	c := make(chan int)
	for range 400 {
		wg.Add(1)
		go w(c, &wg)
	}
	time.Sleep(200 * time.Millisecond)
	close(c)
	wg.Wait()
	fmt.Println("done")
}
