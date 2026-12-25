package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
)

func main() {
	n := 1000
	if s := os.Getenv("N"); s != "" {
		n, _ = strconv.Atoi(s)
	}
	c := make(chan int)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() { <-c; wg.Done() }()
	}
	for i := 0; i < n; i++ {
		c <- i
	}
	wg.Wait()
	fmt.Println("done")
}
