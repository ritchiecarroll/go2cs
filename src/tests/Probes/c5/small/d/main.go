package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() int { defer wg.Done(); fmt.Println("g"); return 1 }()
	wg.Wait()
	f := func() int { fmt.Println("d"); return 1 }
	defer f()
	fmt.Println("m")
}
