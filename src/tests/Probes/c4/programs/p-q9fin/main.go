package main

import (
	"fmt"
	"runtime"
	"time"
)

type T struct{ b [64]byte }

func main() {
	c := make(chan bool, 1)
	x := &T{}
	runtime.SetFinalizer(x, func(*T) { c <- true })
	x = nil
	for range 20 {
		runtime.GC()
		select {
		case <-c:
			fmt.Println("finalized")
			return
		case <-time.After(20 * time.Millisecond):
		}
	}
	fmt.Println("never")
}
