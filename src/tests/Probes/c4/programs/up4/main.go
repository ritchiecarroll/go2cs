package main

import (
	"fmt"
	"runtime"
	"time"
)

type E struct{}

func (E) Error() string { return "boom" }

func seq(yield func(int) bool) {
	defer fmt.Println("rollback")
	if !yield(1) {
		fmt.Println("stopped")
	}
	fmt.Println("after")
}

func outer(yield func(int) bool) {
	defer fmt.Println("outer defer")
	for v := range seq {
		time.Sleep(1)
		if !yield(v) {
			return
		}
	}
	fmt.Println("outer after")
}

var _ = runtime.Goexit

func main() {
	defer fmt.Println("main defer")
	go func() {
		time.Sleep(300 * time.Millisecond)
		fmt.Println("other")
		panic("end")
	}()
	for range outer {
		time.Sleep(1)
		runtime.Goexit()
	}
}
