package main

import (
	"fmt"
	"sync"
	"time"
	"two/lib"
)

func main() {
	p := lib.New(300)
	go func() {
		for i := 0; i < 1000; i++ {
			p.Send(i)
		}
	}()
	s := 0
	for i := 0; i < 1000; i++ {
		s += p.Get()
	}
	p.Close()
	fmt.Println(s)
	c := make(chan int)
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() { lib.Wait(c); wg.Done() }()
	}
	time.Sleep(100 * time.Millisecond)
	close(c)
	wg.Wait()
	fmt.Println("done")
}
