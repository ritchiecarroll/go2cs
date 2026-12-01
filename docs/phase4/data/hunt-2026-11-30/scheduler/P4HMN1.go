package main

import (
	"fmt"
	"iter"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

type worker interface{ work(c chan int) int }

type adder struct{ base int }

func (a *adder) work(c chan int) int { return a.base + <-c }

type valw struct{ k int }

func (v valw) work(c chan int) int { return v.k * <-c }

func gen[T any](c chan T, n int) []T {
	var out []T
	for i := 0; i < n; i++ {
		out = append(out, <-c)
	}
	return out
}

func feed(c chan int, vals ...int) {
	go func() {
		for _, v := range vals {
			c <- v
		}
	}()
}

func seq(c chan int, n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 0; i < n; i++ {
			if !yield(<-c) {
				return
			}
		}
	}
}

func main() {
	// 1: mutex locked in one goroutine, unlocked in another (legal in Go).
	var mu sync.Mutex
	mu.Lock()
	done := make(chan bool)
	go func() {
		time.Sleep(2 * time.Millisecond)
		mu.Unlock()
		done <- true
	}()
	<-done
	mu.Lock()
	fmt.Println("1 cross-goroutine unlock ok")
	mu.Unlock()

	// 1b: RWMutex RLock in main, RUnlock in goroutine, then writer proceeds.
	var rw sync.RWMutex
	rw.RLock()
	go func() { rw.RUnlock() }()
	rw.Lock()
	fmt.Println("1b cross-goroutine RUnlock ok")
	rw.Unlock()

	// 2: blocking inside a callback from the standard library, many goroutines at once.
	const G = 64
	var wg sync.WaitGroup
	gate := make(chan struct{})
	results := make([]string, G)
	for g := 0; g < G; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			xs := []int{3, 1, 2}
			sort.Slice(xs, func(i, j int) bool {
				<-gate
				return xs[i] < xs[j]
			})
			slices.SortFunc(xs, func(a, b int) int { <-gate; return b - a })
			s := strings.Map(func(r rune) rune { <-gate; return r + 1 }, "abc")
			results[g] = fmt.Sprint(xs, s)
		}()
	}
	go func() {
		for {
			select {
			case gate <- struct{}{}:
			case <-done:
				return
			}
		}
	}()
	wg.Wait()
	same := true
	for _, r := range results {
		same = same && r == results[0]
	}
	fmt.Println("2", results[0], same)

	// 3: sync.Once whose function blocks while others call Do.
	var once sync.Once
	release := make(chan bool)
	var owg sync.WaitGroup
	order := make(chan string, 10)
	for i := 0; i < 5; i++ {
		owg.Add(1)
		go func() {
			defer owg.Done()
			once.Do(func() { <-release; order <- "init" })
			order <- "after"
		}()
	}
	time.Sleep(5 * time.Millisecond)
	release <- true
	owg.Wait()
	close(order)
	var seen []string
	for s := range order {
		seen = append(seen, s)
	}
	fmt.Println("3", seen[0], len(seen))

	// 4: interface dispatch, method values, function values and generics as goroutine bodies.
	c := make(chan int)
	res := make(chan int, 10)
	var ws = []worker{&adder{10}, valw{3}}
	for _, w := range ws {
		go func() { res <- w.work(c) }()
	}
	f := (&adder{100}).work
	go func() { res <- f(c) }()
	feed(c, 1, 2, 3)
	got := []int{<-res, <-res, <-res}
	slices.Sort(got)
	fmt.Println("4 count", len(got))
	sc := make(chan string)
	go func() { sc <- "x"; sc <- "y" }()
	fmt.Println("4 generic", gen(sc, 2))

	// 5: blocking inside a range-over-func body and iterator.
	ic := make(chan int)
	feed(ic, 5, 6, 7, 8)
	sum := 0
	for v := range seq(ic, 4) {
		sum += v
		if v == 7 {
			break
		}
	}
	fmt.Println("5", sum, <-ic)

	// 6: blocking in a deferred call inside a goroutine, plus recover.
	dc := make(chan string)
	out := make(chan string)
	go func() {
		defer func() {
			r := recover()
			out <- fmt.Sprint("recovered ", r, " then ", <-dc)
		}()
		panic("p6")
	}()
	dc <- "deferred receive"
	fmt.Println("6", <-out)

	// 7: 5000 goroutines parked on one channel, released by close.
	start := make(chan struct{})
	var cnt sync.WaitGroup
	var tot int64
	var tmu sync.Mutex
	for i := 0; i < 5000; i++ {
		cnt.Add(1)
		go func() {
			defer cnt.Done()
			<-start
			tmu.Lock()
			tot += int64(i)
			tmu.Unlock()
		}()
	}
	close(start)
	cnt.Wait()
	fmt.Println("7", tot)

	// 8: goroutine blocked in a callback of sync.Map.Range.
	var sm sync.Map
	for i := 0; i < 3; i++ {
		sm.Store(i, i*i)
	}
	rc := make(chan int)
	go func() {
		s := 0
		sm.Range(func(k, v any) bool { s += v.(int) + <-rc; return true })
		rc <- s
	}()
	rc <- 1
	rc <- 1
	rc <- 1
	fmt.Println("8", <-rc)

	// 9: Gosched yields under a single P.
	prev := runtime.GOMAXPROCS(1)
	var flag bool
	var fwg sync.WaitGroup
	fwg.Add(1)
	go func() { defer fwg.Done(); flag = true }()
	for i := 0; i < 100 && !flag; i++ {
		runtime.Gosched()
	}
	fwg.Wait()
	runtime.GOMAXPROCS(prev)
	fmt.Println("9", flag)
	close(done)
	fmt.Println("end")
}
