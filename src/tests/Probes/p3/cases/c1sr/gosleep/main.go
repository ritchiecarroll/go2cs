package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	for round := 0; round < 10; round++ {
		var mu sync.RWMutex
		var back sync.WaitGroup
		mu.Lock()
		for i := 0; i < 20; i++ {
			back.Add(1)
			go func() {
				mu.RLock()
				mu.RUnlock()
				back.Done()
			}()
		}
		time.Sleep(5 * time.Millisecond)
		mu.Unlock()
		back.Wait()

		done := make(chan time.Duration)
		go func() {
			start := time.Now()
			time.Sleep(30 * time.Millisecond)
			done <- time.Since(start)
		}()
		fmt.Printf(" %.1fms", float64((<-done).Microseconds())/1000)
		time.Sleep(400 * time.Millisecond)
	}
	fmt.Println()
}
