package main

import (
	"fmt"
	"time"
)

func worker(jobs <-chan int, quit <-chan struct{}, out chan<- string) {
	defer close(out)
loop:
	for {
		select {
		case j, ok := <-jobs:
			if !ok {
				out <- "jobs closed"
				break loop
			}
			if j%2 == 0 {
				continue loop
			}
			switch {
			case j > 5:
				out <- "big"
				break
			default:
				out <- fmt.Sprint("odd ", j)
			}
		case <-quit:
			out <- "quit"
			return
		}
	}
	out <- "after loop"
}

func main() {
	jobs := make(chan int)
	quit := make(chan struct{})
	out := make(chan string, 100)
	go worker(jobs, quit, out)
	for i := 1; i <= 7; i++ {
		jobs <- i
	}
	close(jobs)
	for s := range out {
		fmt.Println(s)
	}
	t := time.NewTimer(time.Hour)
	select {
	case <-t.C:
		fmt.Println("timer")
	default:
		fmt.Println("default")
	}
	var nilch chan int
	select {
	case v := <-nilch:
		fmt.Println("nil recv", v)
	case <-time.After(10 * time.Millisecond):
		fmt.Println("after")
	}
}
