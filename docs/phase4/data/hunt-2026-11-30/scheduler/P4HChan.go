package main

import (
	"fmt"
	"runtime"
	"sort"
	"sync"
	"time"
)

func try(name string, f func()) {
	defer func() { fmt.Println(name, "recovered:", recover()) }()
	f()
}

func producer(n int) <-chan int {
	c := make(chan int)
	go func() {
		defer close(c)
		for i := range n {
			c <- i
		}
	}()
	return c
}

func main() {
	s := 0
	for v := range producer(5) {
		s += v
	}
	fmt.Println("1 range sum", s)

	b := make(chan string, 3)
	b <- "x"
	b <- "y"
	close(b)
	fmt.Println("2 len cap after close", len(b), cap(b))
	for v := range b {
		fmt.Println("2 drained", v)
	}
	v, ok := <-b
	fmt.Printf("2 after drain %q %v\n", v, ok)

	try("3 send on closed", func() { b <- "z" })
	try("3 close closed", func() { close(b) })
	try("3 close nil", func() { var n chan int; close(n) })
	try("3 make negative", func() { k := -1; _ = make(chan int, k) })

	// channel of channels: request/response
	type req struct {
		n    int
		resp chan int
	}
	reqs := make(chan req)
	go func() {
		for r := range reqs {
			r.resp <- r.n * r.n
		}
	}()
	tot := 0
	for i := 1; i <= 4; i++ {
		rc := make(chan int)
		reqs <- req{i, rc}
		tot += <-rc
	}
	close(reqs)
	fmt.Println("4 squares", tot)

	// direction conversion and nil receive in select with timeout
	var bidir = make(chan int, 1)
	var sendOnly chan<- int = bidir
	var recvOnly <-chan int = bidir
	sendOnly <- 9
	fmt.Println("5", <-recvOnly)

	// fan-in with WaitGroup closing the output
	out := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 3; j++ {
				out <- w*10 + j
			}
		}()
	}
	go func() { wg.Wait(); close(out) }()
	all := []int{}
	for v := range out {
		all = append(all, v)
	}
	sort.Ints(all)
	fmt.Println("6 fan-in", all)

	// closures capture per-iteration loop variables
	res := make([]int, 5)
	var wg2 sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg2.Add(1)
		go func() { defer wg2.Done(); res[i] = i * i }()
	}
	wg2.Wait()
	fmt.Println("7 per-iteration i", res)
	names := []string{"a", "b", "c"}
	got := make(chan string, 3)
	for _, n := range names {
		go func() { got <- n }()
	}
	gs := []string{<-got, <-got, <-got}
	sort.Strings(gs)
	fmt.Println("8 per-iteration range", gs)

	// a captured variable written after the goroutine starts, read after a sync point
	shared := 1
	step := make(chan bool)
	seen := make(chan int)
	go func() { <-step; seen <- shared }()
	shared = 2
	step <- true
	fmt.Println("9 sees later write", <-seen)

	// go statement arguments are evaluated at the go statement
	x := 1
	argSeen := make(chan int)
	go func(v int) { argSeen <- v }(x)
	x = 2
	fmt.Println("10 arg at go stmt", <-argSeen)
	var cnt struct{ n int }
	cnt.n = 5
	pc := &cnt
	go func(n int) { argSeen <- n }(pc.n)
	pc.n = 6
	fmt.Println("10b field arg", <-argSeen)

	// a method value as a go statement's function
	t := tally{name: "t"}
	ms := make(chan string)
	go t.report(ms)
	t.name = "changed"
	fmt.Println("11 method value receiver copied", <-ms)

	// unbuffered handoff ordering: ping-pong
	ping, pong := make(chan int), make(chan int)
	go func() {
		for v := range ping {
			pong <- v + 1
		}
		close(pong)
	}()
	seq := []int{}
	val := 0
	for i := 0; i < 5; i++ {
		ping <- val
		val = <-pong
		seq = append(seq, val)
	}
	close(ping)
	_, okp := <-pong
	fmt.Println("12 ping-pong", seq, okp)

	// NumGoroutine returns to its start after the goroutines exit
	base := runtime.NumGoroutine()
	for i := 0; i < 50; i++ {
		time.Sleep(2 * time.Millisecond)
		if n := runtime.NumGoroutine(); n != base {
			base, i = n, 0
		}
	}
	var wg3 sync.WaitGroup
	gate := make(chan struct{})
	for i := 0; i < 10; i++ {
		wg3.Add(1)
		go func() { defer wg3.Done(); <-gate }()
	}
	time.Sleep(5 * time.Millisecond)
	during := runtime.NumGoroutine()
	close(gate)
	wg3.Wait()
	settled := false
	for i := 0; i < 200; i++ {
		if runtime.NumGoroutine() == base {
			settled = true
			break
		}
		time.Sleep(time.Millisecond)
	}
	fmt.Println("13 numgoroutine during", during-base, "settled", settled)

	// Gosched lets another goroutine run on GOMAXPROCS(1)
	prev := runtime.GOMAXPROCS(1)
	flag := make(chan bool, 1)
	go func() { flag <- true }()
	for i := 0; i < 100 && len(flag) == 0; i++ {
		runtime.Gosched()
	}
	fmt.Println("14 gosched ran other", len(flag) == 1)
	runtime.GOMAXPROCS(prev)

	// recover inside a goroutine; the program goes on
	rec := make(chan any)
	go func() {
		defer func() { rec <- recover() }()
		var m map[string]int
		m["x"] = 1
	}()
	fmt.Println("15 goroutine recovered:", <-rec)
	go func() {
		defer func() { rec <- recover() }()
		var arr []int
		_ = arr[3]
	}()
	fmt.Println("15b goroutine recovered:", <-rec)

	// Goexit runs deferred calls; recover returns nil there; others go on
	ge := make(chan string, 3)
	go func() {
		defer func() { ge <- fmt.Sprint("deferred, recover=", recover()) }()
		func() {
			defer func() { ge <- "inner deferred" }()
			runtime.Goexit()
		}()
		ge <- "unreached"
	}()
	fmt.Println("16", <-ge, "|", <-ge)
	var wg4 sync.WaitGroup
	wg4.Add(1)
	go func() { defer wg4.Done(); runtime.Goexit() }()
	wg4.Wait()
	fmt.Println("16b goexit with deferred Done")

	// panic during Goexit's deferred calls replaces it, and recover sees it
	pg := make(chan any)
	go func() {
		defer func() { pg <- recover() }()
		defer panic("panic in defer after goexit")
		runtime.Goexit()
	}()
	fmt.Println("17", <-pg)
	fmt.Println("end")
}

type tally struct{ name string }

func (t tally) report(c chan string) { c <- t.name }
