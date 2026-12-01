package main

import (
	"fmt"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type request struct {
	n     int
	reply chan int
}

func main() {
	// 1: 1000 goroutines all blocked at once inside a standard-library callback; released only when all arrived.
	const N = 1000
	var arrived atomic.Int32
	gate := make(chan struct{})
	var wg sync.WaitGroup
	for g := 0; g < N; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			xs := []int{2, 1}
			first := true
			sort.Slice(xs, func(i, j int) bool {
				if first {
					first = false
					arrived.Add(1)
					<-gate
				}
				return xs[i] < xs[j]
			})
		}()
	}
	deadline := time.Now().Add(20 * time.Second)
	for arrived.Load() < N && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	fmt.Println("1 all arrived", arrived.Load() == N)
	close(gate)
	wg.Wait()

	// 2: spinners on an atomic flag, more than the CPUs, released by main after a sleep.
	var flag atomic.Bool
	spinners := runtime.NumCPU()*2 + 2
	var done atomic.Int32
	var swg sync.WaitGroup
	for i := 0; i < spinners; i++ {
		swg.Add(1)
		go func() {
			defer swg.Done()
			for !flag.Load() {
			}
			done.Add(1)
		}()
	}
	time.Sleep(10 * time.Millisecond)
	flag.Store(true)
	swg.Wait()
	fmt.Println("2 spinners finished", int(done.Load()) == spinners)

	// 3: request/response over a channel of channels, server goroutine.
	reqs := make(chan request)
	go func() {
		for r := range reqs {
			r.reply <- r.n * r.n
		}
	}()
	total := 0
	for i := 1; i <= 10; i++ {
		rc := make(chan int)
		reqs <- request{i, rc}
		total += <-rc
	}
	close(reqs)
	fmt.Println("3", total)

	// 4: worker pool, results placed by index.
	jobs := make(chan int)
	out := make([]string, 20)
	var pwg sync.WaitGroup
	for w := 0; w < 4; w++ {
		pwg.Add(1)
		go func() {
			defer pwg.Done()
			for j := range jobs {
				out[j] = strings.Repeat("x", j%3)
			}
		}()
	}
	for j := 0; j < 20; j++ {
		jobs <- j
	}
	close(jobs)
	pwg.Wait()
	fmt.Println("4", strings.Join(out, "|"))

	// 5: WaitGroup reused across rounds.
	var rwg sync.WaitGroup
	sum := int64(0)
	for round := 0; round < 3; round++ {
		for i := 0; i < 10; i++ {
			rwg.Add(1)
			go func() { defer rwg.Done(); atomic.AddInt64(&sum, int64(round)) }()
		}
		rwg.Wait()
	}
	fmt.Println("5", sum)

	// 6: happens-before through an unbuffered channel and through Mutex.
	var data [100]int
	ready := make(chan bool)
	go func() {
		for i := range data {
			data[i] = i
		}
		ready <- true
	}()
	<-ready
	s := 0
	for _, v := range data {
		s += v
	}
	fmt.Println("6", s)

	// 7: atomic.Value, atomic.Pointer, CompareAndSwap races with a winner.
	var av atomic.Value
	av.Store("a")
	fmt.Println("7 swap", av.Swap("b"), av.CompareAndSwap("b", "c"), av.Load())
	type cfg struct{ v int }
	var ap atomic.Pointer[cfg]
	fmt.Println("7 nil", ap.Load() == nil)
	var winners atomic.Int32
	var cwg sync.WaitGroup
	first := &cfg{1}
	for i := 0; i < 50; i++ {
		cwg.Add(1)
		go func() {
			defer cwg.Done()
			if ap.CompareAndSwap(nil, first) {
				winners.Add(1)
			}
		}()
	}
	cwg.Wait()
	fmt.Println("7 one winner", winners.Load(), ap.Load().v)

	// 8: goroutines sleeping different durations wake in order.
	order := make(chan int, 5)
	for _, d := range []int{50, 10, 40, 20, 30} {
		go func() {
			time.Sleep(time.Duration(d) * time.Millisecond)
			order <- d
		}()
	}
	var got []int
	for i := 0; i < 5; i++ {
		got = append(got, <-order)
	}
	fmt.Println("8", got)

	// 9: closing a channel releases receivers polling in select with default.
	stop := make(chan struct{})
	var polls atomic.Int64
	var qwg sync.WaitGroup
	for i := 0; i < 8; i++ {
		qwg.Add(1)
		go func() {
			defer qwg.Done()
			for {
				select {
				case <-stop:
					return
				default:
					polls.Add(1)
					runtime.Gosched()
				}
			}
		}()
	}
	time.Sleep(5 * time.Millisecond)
	close(stop)
	qwg.Wait()
	fmt.Println("9 pollers stopped", polls.Load() > 0)

	// 10: LockOSThread inside a goroutine, then blocking.
	lc := make(chan int)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		lc <- 1
		lc <- <-lc + 1
	}()
	<-lc
	lc <- 41
	fmt.Println("10", <-lc)
	fmt.Println("end")
}
