package main

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

func round() []int {
	order := make(chan int, 5)
	for _, d := range []int{50, 10, 40, 20, 30} {
		go func() {
			time.Sleep(time.Duration(d) * time.Millisecond)
			order <- d
		}()
	}
	var got []int
	for i := 0; i < 5; i++ {
		got = append(got, <-order)
	}
	return got
}

func main() {
	for i := 0; i < 3; i++ {
		fmt.Println("fresh", round())
	}
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); time.Sleep(time.Millisecond) }()
	}
	wg.Wait()
	for i := 0; i < 3; i++ {
		fmt.Println("after 1000 sleepers", round())
	}
	var flag atomic.Bool
	var swg sync.WaitGroup
	for i := 0; i < runtime.NumCPU()*2+2; i++ {
		swg.Add(1)
		go func() {
			defer swg.Done()
			for !flag.Load() {
			}
		}()
	}
	time.Sleep(10 * time.Millisecond)
	flag.Store(true)
	swg.Wait()
	for i := 0; i < 3; i++ {
		fmt.Println("after spinners", round())
	}
}
