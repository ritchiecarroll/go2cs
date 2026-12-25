package main

import (
	"fmt"
	"sync"
	"time"
)
var _ = time.Now

func worker(jobs <-chan int, out chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for j := range jobs {
		time.Sleep(time.Millisecond)
		out <- j
	}
}
func main() {
	jobs, out := make(chan int), make(chan int, 16)
	var wg sync.WaitGroup
	for i := 0; i < 400; i++ {
		wg.Add(1)
		go worker(jobs, out, &wg)
	}
	go func() {
		for i := 0; i < 2000; i++ {
			jobs <- i
		}
		close(jobs)
		wg.Wait()
		close(out)
	}()
	s := 0
	for r := range out {
		s += r
	}
	fmt.Println(s)
}
