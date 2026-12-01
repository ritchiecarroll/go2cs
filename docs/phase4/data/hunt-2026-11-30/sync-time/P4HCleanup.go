package main

import (
	"fmt"
	"runtime"
	"time"
	"weak"
)

type res struct {
	id  int
	buf []byte
}

func waitFor(c chan string, n int) []string {
	var got []string
	deadline := time.After(10 * time.Second)
	for len(got) < n {
		runtime.GC()
		select {
		case s := <-c:
			got = append(got, s)
		case <-time.After(5 * time.Millisecond):
		case <-deadline:
			return got
		}
	}
	return got
}

func main() {
	c := make(chan string, 10)
	func() {
		r := &res{1, make([]byte, 1<<16)}
		runtime.SetFinalizer(r, func(r *res) { c <- fmt.Sprint("finalizer ", r.id) })
	}()
	fmt.Println("1", waitFor(c, 1))

	func() {
		r := &res{2, make([]byte, 1<<16)}
		runtime.AddCleanup(r, func(id int) { c <- fmt.Sprint("cleanup ", id) }, r.id)
	}()
	fmt.Println("2", waitFor(c, 1))

	var wp weak.Pointer[res]
	func() {
		r := &res{3, make([]byte, 1<<16)}
		wp = weak.Make(r)
		fmt.Println("3 live", wp.Value() != nil)
	}()
	cleared := false
	for i := 0; i < 200 && !cleared; i++ {
		runtime.GC()
		cleared = wp.Value() == nil
		time.Sleep(time.Millisecond)
	}
	fmt.Println("3 cleared", cleared)

	keep := &res{4, nil}
	stop := runtime.AddCleanup(keep, func(int) { c <- "stopped cleanup ran" }, 0)
	stop.Stop()
	keep = nil
	runtime.GC()
	time.Sleep(20 * time.Millisecond)
	select {
	case s := <-c:
		fmt.Println("4", s)
	default:
		fmt.Println("4 stopped cleanup did not run")
	}
	fmt.Println("end")
}
