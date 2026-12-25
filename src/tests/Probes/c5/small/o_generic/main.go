package main

import (
	"fmt"
	"sync"
	"time"
)
func wait[T any](c chan T) T { return <-c }

func main() {
	var wg sync.WaitGroup
	c := make(chan int)
	for i := 0; i < 400; i++ {
		wg.Add(1)
		go func() { wait(c); wg.Done() }()
	}
	time.Sleep(200 * time.Millisecond)
	close(c)
	wg.Wait()
	fmt.Println("done")
}
