package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { var c chan int; <-c }()
	fmt.Println("start")
	wg.Wait()
}
