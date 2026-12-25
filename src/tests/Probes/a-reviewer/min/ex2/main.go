// Ends that Go calls fatal errors (no recover reaches them), and deep recursion on the main goroutine.
package main

import (
	"fmt"
	"os"
	"sync"
)

func depth(n int) int {
	if n == 0 {
		return 0
	}
	return 1 + depth(n-1)
}

func forever(n int) int { return forever(n+1) + 1 }

func main() {
	mode := "none"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	defer fmt.Println("main deferred")
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recovered:", r)
		}
	}()
	fmt.Println("start", mode)
	switch mode {
	case "unlock":
		var mu sync.Mutex
		mu.Unlock()
	case "runlock":
		var mu sync.RWMutex
		mu.RUnlock()
	case "rwunlock":
		var mu sync.RWMutex
		mu.Unlock()
	case "condwait":
		var mu sync.Mutex
		c := sync.NewCond(&mu)
		c.Wait()
	case "wgnegative":
		var wg sync.WaitGroup
		wg.Done()
	case "deep100k":
		fmt.Println(depth(100000))
	case "deep1m":
		fmt.Println(depth(1000000))
	case "deep10m":
		fmt.Println(depth(10000000))
	case "overflow":
		fmt.Println(forever(0))
	}
	fmt.Println("end")
}
