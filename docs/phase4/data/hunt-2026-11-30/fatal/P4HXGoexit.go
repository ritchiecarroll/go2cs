package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	defer fmt.Println("main defer runs before the fatal error")
	go func() {
		time.Sleep(50 * time.Millisecond)
		fmt.Println("other goroutine finished")
	}()
	runtime.Goexit()
	fmt.Println("unreached")
}
