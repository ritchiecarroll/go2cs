package main

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
)

func catch(what string, f func()) {
	defer func() {
		r := recover()
		_, isRE := r.(runtime.Error)
		fmt.Printf("%s: %T %v runtimeError=%v\n", what, r, r, isRE)
	}()
	f()
	fmt.Printf("%s: no panic\n", what)
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "unlock":
			var mu sync.Mutex
			mu.Unlock()
		case "runlock":
			var rw sync.RWMutex
			rw.RUnlock()
		case "wunlock":
			var rw sync.RWMutex
			rw.Unlock()
		case "closenil":
			var c chan int
			close(c)
		}
		return
	}
	var wg sync.WaitGroup
	catch("negative WaitGroup", func() { wg.Add(1); wg.Done(); wg.Done() })
	var once sync.Once
	catch("Once panics", func() { once.Do(func() { panic("in once") }) })
	ran := false
	once.Do(func() { ran = true })
	fmt.Println("Once ran again after a panic:", ran)
	var v atomic.Value
	catch("atomic.Value nil", func() { v.Store(nil) })
	v.Store(1)
	catch("atomic.Value type", func() { v.Store("s") })
	catch("atomic.Value CAS type", func() { v.CompareAndSwap(1, "s") })
	fmt.Println("Load:", v.Load())
	var ai atomic.Int64
	ai.Add(5)
	fmt.Println(ai.Load(), ai.CompareAndSwap(5, 7), ai.Swap(9), ai.Load())
	var ptr atomic.Pointer[int]
	x := 3
	fmt.Println(ptr.Load() == nil, ptr.CompareAndSwap(nil, &x), *ptr.Load())
	var mu sync.Mutex
	fmt.Println("TryLock:", mu.TryLock(), mu.TryLock())
	mu.Unlock()
	var rw sync.RWMutex
	rw.RLock()
	fmt.Println("TryLock under RLock:", rw.TryLock(), rw.TryRLock())
	rw.RUnlock()
	rw.RUnlock()
	cond := sync.NewCond(&mu)
	done := make(chan bool)
	ready := false
	go func() {
		mu.Lock()
		for !ready {
			cond.Wait()
		}
		mu.Unlock()
		done <- true
	}()
	mu.Lock()
	ready = true
	cond.Broadcast()
	mu.Unlock()
	fmt.Println("cond:", <-done)
	var m sync.Map
	m.Store("a", 1)
	act, loaded := m.LoadOrStore("a", 2)
	val, ok := m.LoadAndDelete("a")
	_, ok2 := m.Load("a")
	fmt.Println(act, loaded, val, ok, ok2)
	m.Store("b", 2)
	prev, swapped := m.Swap("b", 3)
	fmt.Println(prev, swapped, m.CompareAndSwap("b", 3, 4), m.CompareAndDelete("b", 9))
	n := 0
	m.Range(func(k, v any) bool { n++; return true })
	fmt.Println("range:", n)
	fn := sync.OnceValue(func() int { return 42 })
	fmt.Println(fn(), fn())
	fv := sync.OnceValues(func() (int, error) { return 1, nil })
	a, err := fv()
	fmt.Println(a, err)
	catch("OnceFunc panics twice", func() {
		f := sync.OnceFunc(func() { panic("once-func") })
		defer func() { recover(); f() }()
		f()
	})
}
