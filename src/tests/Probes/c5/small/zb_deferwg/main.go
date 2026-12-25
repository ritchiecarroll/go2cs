package main

import (
	"fmt"
	"sync"
	"time"
)

func w(c chan int, wg *sync.WaitGroup) { defer wg.Done(); <-c }

func main() {
	var wg sync.WaitGroup
	c := make(chan int); f := w
	for range 400 {
		wg.Add(1)
		go f(c, &wg)
	}
	time.Sleep(200 * time.Millisecond)
	close(c)
	wg.Wait()
	fmt.Println("done")
}
