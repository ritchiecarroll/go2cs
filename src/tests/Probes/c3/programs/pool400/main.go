package main

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

type sem chan struct{}

func threads() string {
	b, _ := os.ReadFile("/proc/self/status")
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "Threads:") {
			return strings.TrimSpace(l[8:])
		}
	}
	return "?"
}
func main() {
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range 400 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				_ = j
			}
		}()
	}
	time.Sleep(300 * time.Millisecond)
	println("range workers", threads())
	for i := range 2000 {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	s := make(sem, 1)
	s <- struct{}{}
	for range 400 {
		wg.Add(1)
		go func() { defer wg.Done(); s <- struct{}{}; <-s }()
	}
	time.Sleep(300 * time.Millisecond)
	println("semaphore", threads())
	<-s
	wg.Wait()
	fmt.Println("ok")
}
