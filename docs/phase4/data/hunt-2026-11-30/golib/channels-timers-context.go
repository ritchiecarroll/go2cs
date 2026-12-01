package main

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"time"
)

func main() {
	c := make(chan int, 3)
	c <- 1
	c <- 2
	fmt.Println("buffered:", len(c), cap(c))
	close(c)
	v, ok := <-c
	v2, ok2 := <-c
	v3, ok3 := <-c
	fmt.Println("drain closed:", v, ok, v2, ok2, v3, ok3)
	n := 0
	for range c {
		n++
	}
	fmt.Println("range closed:", n)

	var nilc chan int
	select {
	case <-nilc:
		fmt.Println("nil recv")
	case nilc <- 1:
		fmt.Println("nil send")
	default:
		fmt.Println("select default with nil cases")
	}

	t := time.NewTimer(time.Hour)
	fmt.Println("timer chan cap/len:", cap(t.C), len(t.C), t.Stop(), t.Stop())
	t2 := time.NewTimer(time.Millisecond)
	time.Sleep(20 * time.Millisecond)
	fmt.Println("expired, Stop reports:", t2.Stop())
	select {
	case <-t2.C:
		fmt.Println("stale value delivered")
	default:
		fmt.Println("no stale value after Stop")
	}
	t3 := time.NewTimer(time.Millisecond)
	time.Sleep(20 * time.Millisecond)
	fmt.Println("Reset of fired timer reports:", t3.Reset(time.Hour))
	select {
	case <-t3.C:
		fmt.Println("stale after Reset")
	default:
		fmt.Println("no stale after Reset")
	}
	tk := time.NewTicker(5 * time.Millisecond)
	<-tk.C
	tk.Reset(time.Hour)
	select {
	case <-tk.C:
		fmt.Println("tick after Reset")
	case <-time.After(30 * time.Millisecond):
		fmt.Println("ticker Reset took")
	}
	tk.Stop()

	ctx, cancel := context.WithCancel(context.Background())
	child, cancelChild := context.WithTimeout(ctx, time.Hour)
	defer cancelChild()
	cancel()
	<-child.Done()
	fmt.Println("context:", ctx.Err(), child.Err(), errors.Is(child.Err(), context.Canceled), context.Cause(child))
	cctx, ccancel := context.WithCancelCause(context.Background())
	ccancel(errors.New("my cause"))
	fmt.Println("cause:", cctx.Err(), context.Cause(cctx))
	dctx, dcancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer dcancel()
	<-dctx.Done()
	fmt.Println("deadline:", dctx.Err(), errors.Is(dctx.Err(), context.DeadlineExceeded))
	stop := context.AfterFunc(dctx, func() {})
	fmt.Println("AfterFunc stop after done:", stop())

	base := runtime.NumGoroutine()
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() { defer wg.Done() }()
	}
	wg.Wait()
	time.Sleep(20 * time.Millisecond)
	fmt.Println("goroutines back to base:", runtime.NumGoroutine() == base)

	res := make(chan string)
	go func() {
		select {
		case res <- "first":
		case <-time.After(time.Second):
		}
	}()
	fmt.Println(<-res)

	unbuf := make(chan int)
	go func() { unbuf <- 42; close(unbuf) }()
	for x := range unbuf {
		fmt.Println("unbuffered:", x)
	}
}
