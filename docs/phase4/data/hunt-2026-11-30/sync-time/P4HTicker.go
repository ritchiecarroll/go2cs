package main

import (
	"fmt"
	"time"
)

func main() {
	// 1: ticker delivers, Stop prevents more.
	tk := time.NewTicker(5 * time.Millisecond)
	n := 0
	for range tk.C {
		n++
		if n == 3 {
			break
		}
	}
	tk.Stop()
	time.Sleep(20 * time.Millisecond)
	select {
	case <-tk.C:
		fmt.Println("1 tick after stop")
	default:
		fmt.Println("1 no tick after stop", n)
	}

	// 2: Reset changes period; Reset after Stop restarts.
	tk.Reset(3 * time.Millisecond)
	<-tk.C
	fmt.Println("2 tick after reset")
	tk.Stop()

	// 3: Reset to a long period discards the pending tick (1.23 semantics).
	tk3 := time.NewTicker(2 * time.Millisecond)
	time.Sleep(10 * time.Millisecond)
	tk3.Reset(time.Hour)
	select {
	case <-tk3.C:
		fmt.Println("3 stale tick")
	default:
		fmt.Println("3 no stale tick")
	}
	tk3.Stop()

	// 4: NewTicker with non-positive panics.
	func() {
		defer func() { fmt.Println("4", recover()) }()
		time.NewTicker(0)
	}()
	func() {
		defer func() { fmt.Println("4b", recover()) }()
		t := time.NewTicker(time.Second)
		t.Reset(-1)
	}()

	// 5: time.Tick nil for d <= 0.
	fmt.Println("5", time.Tick(0) == nil, time.Tick(time.Hour) != nil)

	// 6: AfterFunc Stop before fire returns true, after fire false.
	fired := make(chan bool, 1)
	af := time.AfterFunc(time.Hour, func() { fired <- true })
	fmt.Println("6 stop pending", af.Stop(), af.Stop())
	af2 := time.AfterFunc(time.Millisecond, func() { fired <- true })
	<-fired
	fmt.Println("6 stop fired", af2.Stop())
	fmt.Println("6 reset fired", af2.Reset(time.Millisecond))
	<-fired
	fmt.Println("6 refired")

	// 7: timer channel with select and Reset in a loop (debounce).
	deb := time.NewTimer(time.Hour)
	events := 0
	for i := 0; i < 5; i++ {
		deb.Reset(4 * time.Millisecond)
		events++
		time.Sleep(time.Millisecond)
	}
	<-deb.C
	fmt.Println("7 debounced", events)

	// 8: zero Timer value: Stop panics? Reset on zero value panics.
	func() {
		defer func() { fmt.Println("8", recover() != nil) }()
		var t time.Timer
		t.Reset(time.Millisecond)
	}()

	// 9: elapsed time ordering with Since and Until.
	start := time.Now()
	time.Sleep(3 * time.Millisecond)
	fmt.Println("9", time.Since(start) >= 3*time.Millisecond, time.Until(start) < 0)
	fmt.Println("end")
}
