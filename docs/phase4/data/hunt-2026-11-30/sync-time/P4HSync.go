package main

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

func try(name string, f func()) {
	defer func() { fmt.Println(name, "recovered:", recover()) }()
	f()
}

type counter struct {
	mu sync.Mutex
	n  map[string]int
}

func (c *counter) inc(k string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n[k]++
}

func main() {
	// Cond broadcast
	var mu sync.Mutex
	cond := sync.NewCond(&mu)
	ready, woke := false, 0
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			for !ready {
				cond.Wait()
			}
			woke++
			mu.Unlock()
		}()
	}
	time.Sleep(5 * time.Millisecond)
	mu.Lock()
	ready = true
	cond.Broadcast()
	mu.Unlock()
	wg.Wait()
	fmt.Println("1 cond broadcast woke", woke)

	// Cond signal: a queue handed out one item per Signal
	var qmu sync.Mutex
	qc := sync.NewCond(&qmu)
	queue := []int{}
	results := make(chan int, 3)
	for i := 0; i < 3; i++ {
		go func() {
			qmu.Lock()
			for len(queue) == 0 {
				qc.Wait()
			}
			v := queue[0]
			queue = queue[1:]
			qmu.Unlock()
			results <- v * 10
		}()
	}
	time.Sleep(5 * time.Millisecond)
	for i := 1; i <= 3; i++ {
		qmu.Lock()
		queue = append(queue, i)
		qc.Signal()
		qmu.Unlock()
	}
	got := []int{<-results, <-results, <-results}
	sort.Ints(got)
	fmt.Println("2 cond signal", got)

	// Once
	var once sync.Once
	try("3 once panic", func() { once.Do(func() { panic("first") }) })
	once.Do(func() { fmt.Println("3 never runs") })
	fmt.Println("3 once done")
	var once2 sync.Once
	n := 0
	var wg2 sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg2.Add(1)
		go func() { defer wg2.Done(); once2.Do(func() { time.Sleep(time.Millisecond); n++ }) }()
	}
	wg2.Wait()
	fmt.Println("4 once ran", n)

	f := sync.OnceFunc(func() { panic("of") })
	try("5a oncefunc", f)
	try("5b oncefunc", f)
	calls := 0
	v := sync.OnceValue(func() int { calls++; return 42 })
	fmt.Println("6", v(), v(), calls)
	vs := sync.OnceValues(func() (int, error) { return 7, errors.New("e") })
	a, err := vs()
	fmt.Println("7", a, err)

	// Pool
	pool := sync.Pool{New: func() any { return new(int) }}
	p := pool.Get().(*int)
	*p = 5
	pool.Put(p)
	fmt.Println("8 pool get non-nil", pool.Get() != nil)
	var np sync.Pool
	fmt.Println("8 empty pool get", np.Get())

	// Mutex and RWMutex try-locks
	var rw sync.RWMutex
	rw.RLock()
	fmt.Println("9 tryrlock", rw.TryRLock(), "trylock", rw.TryLock())
	rw.RUnlock()
	rw.RUnlock()
	fmt.Println("9 trylock", rw.TryLock(), "tryrlock", rw.TryRLock())
	rw.Unlock()
	var m2 sync.Mutex
	fmt.Println("10", m2.TryLock(), m2.TryLock())
	m2.Unlock()

	// A writer waiting blocks new readers.
	var rw2 sync.RWMutex
	rw2.RLock()
	wdone := make(chan bool)
	go func() { rw2.Lock(); wdone <- true; rw2.Unlock() }()
	time.Sleep(10 * time.Millisecond)
	fmt.Println("11 reader blocked by waiting writer", !rw2.TryRLock())
	rw2.RUnlock()
	<-wdone

	// Contended counter
	c := counter{n: map[string]int{}}
	var wg3 sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg3.Add(1)
		go func() { defer wg3.Done(); c.inc([]string{"x", "y"}[i%2]) }()
	}
	wg3.Wait()
	fmt.Println("12", c.n)

	// sync.Map
	var sm sync.Map
	sm.Store("a", 1)
	act, loaded := sm.LoadOrStore("a", 2)
	fmt.Println("13", act, loaded)
	prev, ok := sm.Swap("a", 3)
	fmt.Println("13 swap", prev, ok, sm.CompareAndSwap("a", 3, 4), sm.CompareAndSwap("a", 3, 5))
	sm.Store("b", 2)
	val, ld := sm.LoadAndDelete("b")
	fmt.Println("13 loadanddelete", val, ld)
	keys := []string{}
	sm.Store("c", 3)
	sm.Range(func(k, v any) bool { keys = append(keys, fmt.Sprint(k, "=", v)); return true })
	sort.Strings(keys)
	fmt.Println("13 range", keys)
	sm.Clear()
	_, ok = sm.Load("a")
	fmt.Println("13 after clear", ok)

	// errgroup shape: first error wins, all finish
	var eg sync.WaitGroup
	var firstErr error
	var eonce sync.Once
	var finished atomic.Int32
	for i := 0; i < 5; i++ {
		eg.Add(1)
		go func() {
			defer eg.Done()
			defer finished.Add(1)
			if i == 3 {
				eonce.Do(func() { firstErr = fmt.Errorf("job %d failed", i) })
			}
		}()
	}
	eg.Wait()
	fmt.Println("14", firstErr, finished.Load())

	// WaitGroup.Go
	var wg4 sync.WaitGroup
	var cnt atomic.Int64
	for i := 0; i < 10; i++ {
		wg4.Go(func() { cnt.Add(int64(i)) })
	}
	wg4.Wait()
	fmt.Println("15 wg.Go", cnt.Load())

	// atomics
	var ab atomic.Bool
	ab.Store(true)
	fmt.Println("16", ab.Swap(false), ab.Load())
	var ap atomic.Pointer[int]
	x := 3
	fmt.Println("16", ap.Load() == nil, ap.CompareAndSwap(nil, &x), *ap.Load())
	var ai atomic.Int32
	fmt.Println("16", ai.Add(5), ai.And(4), ai.Or(3), ai.Load())
	var av atomic.Value
	av.Store("s")
	try("17 value type change", func() { av.Store(1) })
	try("17 value nil", func() { av.Store(nil) })
	fmt.Println("17", av.Load())

	try("18 negative wg", func() { var w sync.WaitGroup; w.Done() })
	try("18 negative add", func() { var w sync.WaitGroup; w.Add(1); w.Add(-2) })

	// A blocked Wait woken by Done from another goroutine
	var wg5 sync.WaitGroup
	wg5.Add(1)
	go func() { time.Sleep(5 * time.Millisecond); wg5.Done() }()
	wg5.Wait()
	fmt.Println("19 wait woke")
	fmt.Println("end")
}
