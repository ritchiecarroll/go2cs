package main

import (
	"fmt"
	"time"
)

func try(name string, f func()) {
	defer func() { fmt.Println(name, "recovered:", recover()) }()
	f()
}

func pending(c <-chan time.Time) string {
	select {
	case <-c:
		return "stale value"
	default:
		return "nothing"
	}
}

func main() {
	t := time.NewTimer(time.Hour)
	fmt.Println("1 cap", cap(t.C), "len", len(t.C))
	fmt.Println("1 stop active", t.Stop())
	fmt.Println("1 stop again", t.Stop())

	t2 := time.NewTimer(time.Millisecond)
	time.Sleep(30 * time.Millisecond)
	fmt.Println("2 len after expiry", len(t2.C))
	fmt.Println("2 stop after expiry", t2.Stop())
	fmt.Println("2 after stop:", pending(t2.C))

	t3 := time.NewTimer(time.Millisecond)
	time.Sleep(30 * time.Millisecond)
	fmt.Println("3 reset after expiry", t3.Reset(time.Hour))
	fmt.Println("3 after reset:", pending(t3.C))
	t3.Stop()

	t4 := time.NewTimer(time.Hour)
	fmt.Println("4 reset active", t4.Reset(time.Millisecond))
	<-t4.C
	fmt.Println("4 fired; stop", t4.Stop(), "reset", t4.Reset(time.Millisecond))
	<-t4.C
	fmt.Println("4 fired again")

	done := make(chan bool)
	af := time.AfterFunc(time.Millisecond, func() { done <- true })
	<-done
	time.Sleep(time.Millisecond)
	fmt.Println("5 afterfunc ran; stop", af.Stop())
	af2 := time.AfterFunc(time.Hour, func() { fmt.Println("never") })
	fmt.Println("5 afterfunc stop", af2.Stop(), "reset", af2.Reset(time.Hour), "stop", af2.Stop())
	fmt.Println("5 afterfunc C is nil", af2.C == nil)

	tk := time.NewTicker(2 * time.Millisecond)
	n := 0
	for range tk.C {
		n++
		if n == 3 {
			break
		}
	}
	tk.Stop()
	time.Sleep(10 * time.Millisecond)
	fmt.Println("6 after ticker stop:", pending(tk.C))
	tk.Reset(time.Millisecond)
	<-tk.C
	fmt.Println("6 tick after reset; cap", cap(tk.C))
	tk.Stop()

	// Many timers fire in deadline order when read one at a time.
	order := make(chan int, 5)
	for i := 5; i >= 1; i-- {
		time.AfterFunc(time.Duration(i)*15*time.Millisecond, func() { order <- i })
	}
	got := []int{}
	for i := 0; i < 5; i++ {
		got = append(got, <-order)
	}
	fmt.Println("7 order", got)

	// A goroutine blocked on a timer channel is woken by Reset to a short duration.
	t5 := time.NewTimer(time.Hour)
	woke := make(chan string)
	go func() { <-t5.C; woke <- "woke" }()
	time.Sleep(5 * time.Millisecond)
	t5.Reset(time.Millisecond)
	select {
	case s := <-woke:
		fmt.Println("8", s)
	case <-time.After(2 * time.Second):
		fmt.Println("8 not woken")
	}

	// Stop on a timer a goroutine waits on leaves it waiting.
	t6 := time.NewTimer(5 * time.Millisecond)
	w6 := make(chan string, 1)
	go func() { <-t6.C; w6 <- "woke" }()
	fmt.Println("9 stop", t6.Stop())
	select {
	case s := <-w6:
		fmt.Println("9", s)
	case <-time.After(50 * time.Millisecond):
		fmt.Println("9 still waiting")
	}

	// time.After and time.Tick in a select loop.
	tick := time.Tick(time.Millisecond)
	deadline := time.After(20 * time.Millisecond)
	k := 0
wait:
	for {
		select {
		case <-tick:
			k++
		case <-deadline:
			break wait
		}
	}
	fmt.Println("10 ticked", k > 3)

	since := time.Now()
	time.Sleep(20 * time.Millisecond)
	el := time.Since(since)
	fmt.Println("11 slept at least 20ms", el >= 20*time.Millisecond, "under 1s", el < time.Second)

	var z time.Timer
	try("12 zero Reset", func() { z.Reset(time.Second) })
	try("12 zero Stop", func() { fmt.Println(z.Stop()) })
	try("13 NewTicker(0)", func() { time.NewTicker(0) })
	try("13 Reset(0)", func() { x := time.NewTicker(time.Hour); x.Reset(-1) })
	fmt.Println("end")
}
