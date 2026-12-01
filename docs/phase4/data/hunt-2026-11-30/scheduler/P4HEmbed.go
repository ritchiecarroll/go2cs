package main

import (
	"fmt"
	"slices"
	"sync"
	"time"
)

type counter struct {
	sync.Mutex
	n map[string]int
}

func (c *counter) inc(k string) {
	c.Lock()
	defer c.Unlock()
	c.n[k]++
}

type store struct {
	*sync.RWMutex
	data []int
}

func (s store) read() int {
	s.RLock()
	defer s.RUnlock()
	return len(s.data)
}

type safe[T any] struct {
	mu sync.Mutex
	v  []T
}

func (s *safe[T]) add(x T) {
	s.mu.Lock()
	s.v = append(s.v, x)
	s.mu.Unlock()
}

func merge[T any](cs ...<-chan T) <-chan T {
	out := make(chan T)
	var wg sync.WaitGroup
	for _, c := range cs {
		wg.Add(1)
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

func emit[T any](vs ...T) <-chan T {
	c := make(chan T)
	go func() {
		defer close(c)
		for _, v := range vs {
			c <- v
		}
	}()
	return c
}

type job interface{ run() string }
type jobA struct{ id int }

func (j jobA) run() string { return fmt.Sprint("A", j.id) }

func use(l sync.Locker, f func()) {
	l.Lock()
	defer l.Unlock()
	f()
}

func main() {
	// 1: embedded Mutex, promoted Lock/Unlock, many goroutines.
	c := &counter{n: map[string]int{}}
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); c.inc([]string{"a", "b"}[i%2]) }()
	}
	wg.Wait()
	fmt.Println("1", c.n["a"], c.n["b"])

	// 2: embedded *RWMutex in a value receiver; writer waits for readers.
	s := store{&sync.RWMutex{}, []int{1, 2, 3}}
	s.Lock()
	done := make(chan int)
	go func() { done <- s.read() }()
	time.Sleep(2 * time.Millisecond)
	s.data = append(s.data, 4)
	s.Unlock()
	fmt.Println("2", <-done)

	// 3: generic struct holding a Mutex.
	var sf safe[string]
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); sf.add(fmt.Sprint(i)) }()
	}
	wg.Wait()
	slices.Sort(sf.v)
	fmt.Println("3", len(sf.v), sf.v[0], sf.v[9])

	// 4: generic fan-in.
	var got []int
	for v := range merge(emit(1, 2, 3), emit(10, 20), emit[int]()) {
		got = append(got, v)
	}
	slices.Sort(got)
	fmt.Println("4", got)
	var gs []string
	for v := range merge(emit("x", "y")) {
		gs = append(gs, v)
	}
	fmt.Println("4b", gs)

	// 5: channel of interface values, including nil.
	jc := make(chan job, 3)
	jc <- jobA{1}
	jc <- nil
	jc <- jobA{2}
	close(jc)
	for j := range jc {
		if j == nil {
			fmt.Println("5 nil job")
			continue
		}
		fmt.Println("5", j.run())
	}

	// 6: sync.Locker through Mutex, RWMutex and RLocker, and Cond on RLocker.
	var m sync.Mutex
	var rw sync.RWMutex
	n := 0
	use(&m, func() { n++ })
	use(&rw, func() { n++ })
	use(rw.RLocker(), func() { n++ })
	fmt.Println("6", n)
	cond := sync.NewCond(rw.RLocker())
	ready := false
	go func() {
		time.Sleep(2 * time.Millisecond)
		rw.Lock()
		ready = true
		rw.Unlock()
		cond.Broadcast()
	}()
	rw.RLock()
	for !ready {
		cond.Wait()
	}
	rw.RUnlock()
	fmt.Println("6 cond on RLocker", ready)

	// 7: method value of a promoted Lock as a goroutine and defer target.
	c2 := &counter{n: map[string]int{}}
	lock, unlock := c2.Lock, c2.Unlock
	lock()
	released := make(chan bool)
	go func() { c2.Lock(); released <- true; c2.Unlock() }()
	time.Sleep(2 * time.Millisecond)
	go unlock()
	fmt.Println("7", <-released)

	// 8: send whose value expression panics inside select is not a send.
	ch := make(chan int, 1)
	func() {
		defer func() { fmt.Println("8 recovered", recover(), len(ch)) }()
		var p *int
		select {
		case ch <- *p:
		default:
		}
	}()

	// 9: range over time.Tick with break.
	k := 0
	for range time.Tick(time.Millisecond) {
		k++
		if k == 3 {
			break
		}
	}
	fmt.Println("9", k)
	fmt.Println("end")
}
