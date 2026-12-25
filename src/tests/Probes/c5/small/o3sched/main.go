package main

import (
	"errors"
	"fmt"
	"os"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"time"
)

type Event struct {
	Topic string
	Data  any
}

type Bus struct {
	mu   sync.RWMutex
	subs map[string][]chan<- Event
	wg   sync.WaitGroup
}

func (b *Bus) Subscribe(topic string, buf int, f func(Event)) (cancel func()) {
	c := make(chan Event, buf)
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.subs == nil {
		b.subs = map[string][]chan<- Event{}
	}
	b.subs[topic] = append(b.subs[topic], c)
	b.wg.Add(1)
	go func() {
		defer b.wg.Done()
		for e := range c {
			f(e)
		}
	}()
	return sync.OnceFunc(func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		l := b.subs[topic]
		for i := range l {
			if l[i] == (chan<- Event)(c) {
				b.subs[topic] = append(l[:i:i], l[i+1:]...)
				close(c)
				return
			}
		}
	})
}

func (b *Bus) Publish(e Event) int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, c := range b.subs[e.Topic] {
		c <- e
	}
	return len(b.subs[e.Topic])
}

type limiter chan struct{}

func (l limiter) run(f func()) { l <- struct{}{}; defer func() { <-l }(); f() }

func tick(n int) (times []int) {
	t := time.NewTicker(2 * time.Millisecond)
	defer t.Stop()
	quit := time.After(time.Second)
loop:
	for {
		select {
		case <-t.C:
			times = append(times, len(times))
			if len(times) == n {
				break loop
			}
		case <-quit:
			fmt.Println("too slow")
			return
		}
	}
	return times
}

func primes(n int) []int {
	gen := func() <-chan int {
		c := make(chan int)
		go func() {
			for i := 2; ; i++ {
				c <- i
			}
		}()
		return c
	}
	filter := func(in <-chan int, p int) <-chan int {
		out := make(chan int)
		go func() {
			for {
				if i := <-in; i%p != 0 {
					out <- i
				}
			}
		}()
		return out
	}
	c, res := gen(), []int(nil)
	for range n {
		p := <-c
		res = append(res, p)
		c = filter(c, p)
	}
	return res
}

type job struct{ id, deps int }

func main() {
	var bus Bus
	var mu sync.Mutex
	got := map[string]int{}
	add := func(who string) func(Event) {
		return func(e Event) {
			mu.Lock()
			defer mu.Unlock()
			got[who+"/"+e.Topic] += e.Data.(int)
		}
	}
	c1 := bus.Subscribe("a", 0, add("one"))
	c2 := bus.Subscribe("a", 5, add("two"))
	c3 := bus.Subscribe("b", 1, add("one"))
	for i := range 10 {
		if n := bus.Publish(Event{"a", i}); n != 2 {
			fmt.Println("subs", n)
		}
	}
	c2()
	c2()
	fmt.Println(bus.Publish(Event{"a", 100}), bus.Publish(Event{"b", 7}), bus.Publish(Event{"c", 1}))
	c1()
	c3()
	bus.wg.Wait()
	keys := make([]string, 0)
	for k := range got {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Println(k, got[k])
	}
	fmt.Println(tick(3), primes(12))
	l := make(limiter, 2)
	var wg sync.WaitGroup
	max, cur := 0, 0
	for range 8 {
		wg.Add(1)
		go l.run(func() {
			defer wg.Done()
			mu.Lock()
			cur++
			if cur > max {
				max = cur
			}
			mu.Unlock()
			time.Sleep(time.Millisecond)
			mu.Lock()
			cur--
			mu.Unlock()
		})
	}
	wg.Wait()
	fmt.Println(max <= 2, cur)
	done := make(chan error, 1)
	go func() {
		var err error
		defer func() { done <- err }()
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("recovered: %v, stack %v", r, strings.Contains(string(debug.Stack()), "main.main.func"))
			}
		}()
		var j []job
		fmt.Println(j[3].id)
	}()
	fmt.Println(<-done)
	var once sync.Once
	for i := range 3 {
		once.Do(func() { fmt.Println("once", i) })
	}
	cond := sync.NewCond(&mu)
	ready := false
	go func() { mu.Lock(); ready = true; mu.Unlock(); cond.Broadcast() }()
	mu.Lock()
	for !ready {
		cond.Wait()
	}
	mu.Unlock()
	defer func() {
		r := recover()
		fmt.Println("main recovered", r)
		defer os.Exit(4)
		panic(errors.New("again"))
	}()
	close(done)
	close(done)
}
