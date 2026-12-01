package main

import (
	"fmt"
	"runtime"
	"sort"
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

func barrier(n int) {
	var arrived atomic.Int32
	gate := make(chan struct{})
	var wg sync.WaitGroup
	for g := 0; g < n; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			xs := []int{2, 1}
			first := true
			sort.Slice(xs, func(i, j int) bool {
				if first {
					first = false
					arrived.Add(1)
					<-gate
				}
				return xs[i] < xs[j]
			})
		}()
	}
	for arrived.Load() < int32(n) {
		time.Sleep(time.Millisecond)
	}
	close(gate)
	wg.Wait()
}

func main() {
	for i := 0; i < 2; i++ {
		fmt.Println("fresh", round())
	}
	start := time.Now()
	barrier(1000)
	fmt.Println("barrier done", time.Since(start) < 20*time.Second)
	for i := 0; i < 6; i++ {
		fmt.Println("after callback barrier", round())
	}
}

func oldMain() {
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
