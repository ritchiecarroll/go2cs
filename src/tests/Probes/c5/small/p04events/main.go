package main

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

type EventType int

const (
	Created EventType = iota
	Updated
	Deleted
)

func (e EventType) String() string {
	return map[EventType]string{Created: "created", Updated: "updated", Deleted: "deleted"}[e]
}

type Event struct {
	Type EventType
	Data map[string]any
	At   time.Time
}
type Handler func(Event) error
type Bus struct {
	mu       sync.RWMutex
	handlers map[EventType][]Handler
	stats    map[EventType]struct{ ok, bad int }
	Middle   []func(Handler) Handler
}

func (b *Bus) On(t EventType, hs ...Handler) (off func()) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.handlers == nil {
		b.handlers = map[EventType][]Handler{}
		b.stats = make(map[EventType]struct{ ok, bad int })
	}
	n := len(b.handlers[t])
	b.handlers[t] = append(b.handlers[t], hs...)
	return func() { b.handlers[t] = b.handlers[t][:n] }
}
func (b *Bus) Emit(e Event) (errs []error) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, h := range b.handlers[e.Type] {
		for i := len(b.Middle) - 1; i >= 0; i-- {
			h = b.Middle[i](h)
		}
		st := b.stats[e.Type]
		if err := h(e); err != nil {
			errs = append(errs, err)
			st.bad++
		} else {
			st.ok++
		}
		b.stats[e.Type] = st
	}
	return
}
func safe(h Handler) Handler {
	return func(e Event) (err error) {
		defer func() {
			switch r := recover().(type) {
			case nil:
			case error:
				err = fmt.Errorf("panic(error): %w", r)
			case string:
				err = fmt.Errorf("panic: %s", r)
			default:
				err = fmt.Errorf("panic?: %v", r)
			}
		}()
		return h(e)
	}
}

type Semaphore chan struct{}

func (s Semaphore) Acquire() { s <- struct{}{} }
func (s Semaphore) Release() { <-s }

type Counter struct {
	sync.Mutex
	n map[string]int
}

func (c *Counter) Inc(k string) {
	c.Lock()
	defer c.Unlock()
	c.n[k]++
}

type RateLimiter struct {
	tokens int
	last   time.Time
}

func producer(n int) (<-chan int, <-chan error) {
	out, errc := make(chan int), make(chan error, 1)
	go func() {
		defer close(out)
		defer close(errc)
		for i := range n {
			if i == 7 {
				errc <- fmt.Errorf("stop at %d", i)
				return
			}
			out <- i
		}
	}()
	return out, errc
}
func merge[T any](cs ...<-chan T) <-chan T {
	out := make(chan T)
	var wg sync.WaitGroup
	wg.Add(len(cs))
	for _, c := range cs {
		go func() {
			defer wg.Done()
			for v := range c {
				out <- v
			}
		}()
	}
	go func() { wg.Wait(); close(out) }()
	return out
}

func main() {
	var bus Bus
	bus.Middle = append(bus.Middle, safe)
	var log []string
	off := bus.On(Created, func(e Event) error {
		log = append(log, fmt.Sprintf("%v:%v", e.Type, e.Data["id"]))
		return nil
	})
	bus.On(Created, func(e Event) error { return fmt.Errorf("no %s", e.Data["name"].(string)) })
	bus.On(Deleted, func(e Event) error { var m map[string]int; m["x"] = 1; return nil }, func(Event) error { panic("boom") }, func(Event) error { panic(42) })
	fmt.Println(bus.Emit(Event{Type: Created, Data: map[string]any{"id": 1, "name": "bob"}}))
	fmt.Println(bus.Emit(Event{Created, map[string]any{"id": 2.5}, time.Time{}}))
	for i, err := range bus.Emit(Event{Type: Deleted}) {
		fmt.Println(i, err)
	}
	off()
	fmt.Println(len(bus.Emit(Event{})), log, bus.stats)
	fmt.Println(Updated, Event{}.At.IsZero())

	sem := make(Semaphore, 2)
	c := Counter{n: map[string]int{}}
	var wg sync.WaitGroup
	var maxMu sync.Mutex
	running, peak := 0, 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			sem.Acquire()
			defer sem.Release()
			maxMu.Lock()
			running++
			peak = max(peak, running)
			maxMu.Unlock()
			runtime.Gosched()
			time.Sleep(time.Millisecond)
			c.Inc([]string{"even", "odd"}[id&1])
			maxMu.Lock()
			running--
			maxMu.Unlock()
		}(i)
	}
	wg.Wait()
	fmt.Println(c.n, peak <= 2, running, len(sem), cap(sem))

	vals, errc := producer(10)
	sum := 0
	for v := range vals {
		sum += v
	}
	fmt.Println(sum, <-errc)
	a, b := make(chan string), make(chan string)
	go func() { defer close(a); for _, s := range strings.Split("a b c", " ") { a <- s } }()
	go func() { defer close(b); b <- "z" }()
	var got []string
	for s := range merge(a, b) {
		got = append(got, s)
	}
	slices.Sort(got)
	fmt.Println(got)
	results := make(chan struct {
		id int
		d  time.Duration
	}, 3)
	for i := range 3 {
		go func() {
			start := time.Now()
			time.Sleep(time.Duration(i) * 5 * time.Millisecond)
			results <- struct {
				id int
				d  time.Duration
			}{i, time.Since(start)}
		}()
	}
	seen := [3]bool{}
	for range 3 {
		r := <-results
		seen[r.id] = r.d >= time.Duration(r.id)*5*time.Millisecond
	}
	fmt.Println(seen)
	timer := time.AfterFunc(time.Hour, func() { fmt.Println("never") })
	fmt.Println(timer.Stop())
	quit := make(chan os.Signal, 1)
	select {
	case s := <-quit:
		fmt.Println(s)
	default:
		fmt.Println("no signal")
	}
	var once sync.Once
	for range 3 {
		once.Do(func() { fmt.Println("init") })
	}
	cond := sync.NewCond(&sync.Mutex{})
	ready := false
	go func() { cond.L.Lock(); ready = true; cond.L.Unlock(); cond.Broadcast() }()
	cond.L.Lock()
	for !ready {
		cond.Wait()
	}
	cond.L.Unlock()
	fmt.Println("ready", ready)
}
