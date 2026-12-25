package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	for i := 0; i < 20; i++ {
		done := make(chan int)
		go func() {
			time.Sleep(time.Millisecond) // main is parked in its receive when this step starts
			done <- i                    // main is made runnable from this step
			runtime.LockOSThread()       // and the goroutine ends locked: Go ends its thread
		}()
		fmt.Println("got", <-done)
	}
	fmt.Println("end")
}
