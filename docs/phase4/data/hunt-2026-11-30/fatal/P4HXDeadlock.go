package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	c := make(chan int)
	wg.Add(1)
	go func() {
		defer wg.Done()
		c <- 1
	}()
	fmt.Println("got", <-c)
	wg.Add(1)
	fmt.Println("waiting")
	wg.Wait()
	fmt.Println("unreached")
}
