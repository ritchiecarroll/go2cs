package main

import (
	"fmt"
	"slices"
	"sync"
	"time"
)

func main() {
	// Module declares go 1.21: loop variables are shared per loop (pre-1.22 semantics).
	var fs []func() int
	for i := 0; i < 3; i++ {
		fs = append(fs, func() int { return i })
	}
	var r []int
	for _, f := range fs {
		r = append(r, f())
	}
	fmt.Println("1 three-clause shared", r)

	var ps []*int
	for _, v := range []int{7, 8, 9} {
		ps = append(ps, &v)
	}
	fmt.Println("2 range shared", *ps[0], *ps[1], *ps[2])

	var mu sync.Mutex
	var wg sync.WaitGroup
	var got []int
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(i int) { defer wg.Done(); mu.Lock(); got = append(got, i); mu.Unlock() }(i)
	}
	wg.Wait()
	slices.Sort(got)
	fmt.Println("3 param copy", got)

	// Pre-1.23 timers: buffered channel, cap 1; Stop after expiry returns false and the value stays.
	t := time.NewTimer(time.Millisecond)
	time.Sleep(10 * time.Millisecond)
	fmt.Println("4 cap", cap(t.C), "len", len(t.C))
	fmt.Println("4 stop after expiry", t.Stop())
	select {
	case <-t.C:
		fmt.Println("4 stale value received")
	default:
		fmt.Println("4 no stale value")
	}
	t2 := time.NewTimer(time.Millisecond)
	time.Sleep(10 * time.Millisecond)
	fmt.Println("5 reset after expiry", t2.Reset(time.Hour))
	select {
	case <-t2.C:
		fmt.Println("5 stale value after reset")
	default:
		fmt.Println("5 no stale value after reset")
	}
	fmt.Println("end")
}
