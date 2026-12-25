package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	c := make(chan int)
	for i := 0; i < 50; i++ {
		go func() { <-c }()
	}
	time.Sleep(50 * time.Millisecond)
	fmt.Println(runtime.NumGoroutine())
	close(c)
	time.Sleep(50 * time.Millisecond)
	fmt.Println(runtime.NumGoroutine(), runtime.GOMAXPROCS(0) == runtime.NumCPU())
}
