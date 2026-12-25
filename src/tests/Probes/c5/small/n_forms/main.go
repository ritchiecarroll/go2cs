package main

import (
	"fmt"
	"sync"
	"time"
)
type runner interface{ run(c chan int) }
type a struct{ n int }

func (x *a) run(c chan int) { <-c }

type unit struct{ f func(chan int) }

func main() {
	var wg sync.WaitGroup
	c := make(chan int)
	var r runner = &a{}
	u := unit{f: func(c chan int) { <-c }}
	for i := 0; i < 100; i++ {
		wg.Add(3)
		go func() { r.run(c); wg.Done() }()
		go func() { f := r.run; f(c); wg.Done() }()
		go func() { u.f(c); wg.Done() }()
	}
	time.Sleep(200 * time.Millisecond)
	close(c)
	wg.Wait()
	fmt.Println("done")
}
