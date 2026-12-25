package main

import (
	"fmt"
	"sync"
	"time"
)

type h struct { c chan int }
func (x *h) get() int { v := <-x.c; return v }

func main() {
	var wg sync.WaitGroup
	x := &h{make(chan int)}
	for range 400 {
		wg.Add(1)
		go func() { x.get(); wg.Done() }()
	}
	time.Sleep(200 * time.Millisecond)
	close(x.c)
	wg.Wait()
	fmt.Println("done")
}
