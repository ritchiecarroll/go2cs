package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("before goroutine panic")

	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer func() {
			recover()
			time.Sleep(500 * time.Millisecond)
			fmt.Println("recovered")
		}()
		defer wg.Done()
		panic("recovered later")
	}()

	wg.Wait()
}
