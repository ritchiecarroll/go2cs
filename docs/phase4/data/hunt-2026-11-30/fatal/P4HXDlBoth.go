package main

import (
	"fmt"
	"sync"
)

func main() {
	var a, b sync.Mutex
	var wg sync.WaitGroup
	start := make(chan bool)
	wg.Add(2)
	go func() { defer wg.Done(); a.Lock(); <-start; b.Lock() }()
	go func() { defer wg.Done(); b.Lock(); <-start; a.Lock() }()
	close(start)
	fmt.Println("waiting")
	wg.Wait()
}
