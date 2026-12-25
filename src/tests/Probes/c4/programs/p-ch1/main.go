package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v [%T]\n", name, r, r)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}

type ev struct {
	n int
	a [2]int
	p *int
}
type key int
type MyCtx struct{ context.Context }

func main() {
	c := make(chan int, 3)
	c <- 1
	c <- 2
	fmt.Println(len(c), cap(c))
	close(c)
	fmt.Println(len(c), cap(c))
	v, ok := <-c
	fmt.Println(v, ok, len(c))
	v, ok = <-c
	fmt.Println(v, ok)
	v, ok = <-c
	fmt.Println(v, ok, <-c)
	try("send closed", func() any { c <- 1; return 0 })
	try("close closed", func() any { close(c); return 0 })
	var nc chan int
	try("close nil", func() any { close(nc); return 0 })
	fmt.Println(len(nc), cap(nc), nc == nil)
	try("neg cap", func() any { n := -1; return make(chan int, n) == nil })
	try("select send closed", func() any {
		select {
		case c <- 1:
		default:
		}
		return 1
	})
	select {
	case <-nc:
		fmt.Println("nil recv")
	case nc <- 1:
		fmt.Println("nil send")
	default:
		fmt.Println("default")
	}
	select {
	case v, ok := <-c:
		fmt.Println("closed recv", v, ok)
	case <-nc:
	}
	// chan of struct, copy semantics
	ce := make(chan ev, 2)
	e := ev{1, [2]int{1, 2}, nil}
	ce <- e
	e.a[0] = 99
	e.n = 5
	r := <-ce
	fmt.Println(r.n, r.a, e.a)
	close(ce)
	z, ok := <-ce
	fmt.Println(z, ok)
	ca := make(chan [2]int, 1)
	arr := [2]int{1, 2}
	ca <- arr
	arr[0] = 7
	got := <-ca
	fmt.Println(got, arr)
	ci := make(chan any, 5)
	ci <- nil
	ci <- 1
	ci <- (*int)(nil)
	ci <- error(nil)
	close(ci)
	for x := range ci {
		fmt.Printf("%v %T|", x, x)
	}
	fmt.Println()
	cs := make(chan string, 1)
	close(cs)
	s, ok := <-cs
	fmt.Printf("%q %v\n", s, ok)
	// eval order in select
	f := func(s string, c chan int) chan int { fmt.Print(s, " "); return c }
	g := func(s string, v int) int { fmt.Print(s, " "); return v }
	bc := make(chan int, 1)
	select {
	case f("a", nc) <- g("va", 1):
	case f("b", bc) <- g("vb", 2):
		fmt.Println("sent b")
	case <-f("c", nc):
	}
	fmt.Println(<-bc)
	var am [3]int
	idx := func() int { fmt.Print("idx "); return 1 }
	bc <- 42
	select {
	case am[idx()] = <-f("z", bc):
	case am[idx()] = <-nc:
	}
	fmt.Println(am)
	bc <- 43
	m := map[string]int{}
	var ok2 bool
	select {
	case m["k"], ok2 = <-bc:
	}
	fmt.Println(m, ok2)
	// chan of chan, func
	cc := make(chan chan int, 1)
	cc <- bc
	(<-cc) <- 9
	fmt.Println(<-bc)
	cf := make(chan func() int, 1)
	cf <- func() int { return 7 }
	fmt.Println((<-cf)())
	fmt.Printf("%T %T %T\n", make(<-chan int), make(chan<- string), make(chan (<-chan int)))
	// unbuffered
	u := make(chan int)
	done := make(chan struct{})
	go func() {
		defer close(done)
		sum := 0
		for x := range u {
			sum += x
		}
		fmt.Println("sum", sum)
	}()
	for i := range 10 {
		u <- i
	}
	close(u)
	<-done
	select {
	case u2 := <-u:
		fmt.Println("u closed", u2)
	default:
		fmt.Println("bad")
	}
	// sync
	var once sync.Once
	for range 3 {
		once.Do(func() { fmt.Println("once") })
	}
	var o2 sync.Once
	try("once panic", func() any { o2.Do(func() { panic("op") }); return 0 })
	try("once again", func() any { o2.Do(func() { panic("op2") }); return "skipped" })
	ov := sync.OnceValue(func() int { fmt.Println("ov"); return 4 })
	fmt.Println(ov(), ov())
	of := sync.OnceFunc(func() { panic("of") })
	try("of1", func() any { of(); return 0 })
	try("of2", func() any { of(); return 0 })
	try("wg neg", func() any { var wg sync.WaitGroup; wg.Done(); return 0 })
	var wg sync.WaitGroup
	var mu sync.Mutex
	var cnt int64
	n := 0
	for range 20 {
		wg.Go(func() { atomic.AddInt64(&cnt, 2); mu.Lock(); n++; mu.Unlock() })
	}
	wg.Wait()
	fmt.Println(cnt, n)
	fmt.Println(mu.TryLock(), mu.TryLock())
	var rw sync.RWMutex
	rw.RLock()
	fmt.Println(rw.TryRLock(), rw.TryLock())
	rw.RUnlock()
	rw.RUnlock()
	fmt.Println(rw.TryLock(), rw.TryRLock())
	var sm sync.Map
	sm.Store("a", 1)
	a, loaded := sm.LoadOrStore("a", 2)
	fmt.Println(a, loaded)
	a, loaded = sm.LoadOrStore("b", 3)
	fmt.Println(a, loaded, sm.CompareAndSwap("a", 1, 10), sm.CompareAndSwap("a", 1, 11))
	a, loaded = sm.LoadAndDelete("a")
	fmt.Println(a, loaded)
	a, loaded = sm.Swap("b", 9)
	fmt.Println(a, loaded, sm.CompareAndDelete("b", 8), sm.CompareAndDelete("b", 9))
	_, loaded = sm.Load("b")
	fmt.Println(loaded)
	try("sm unhash", func() any { sm.Store([]int{1}, 1); return 0 })
	try("sm cas uncmp", func() any { sm.Store("s", []int{1}); return sm.CompareAndSwap("s", []int{1}, 2) })
	pl := sync.Pool{New: func() any { return new(bytes.Buffer) }}
	b := pl.Get().(*bytes.Buffer)
	b.WriteString("x")
	fmt.Println(b.Len())
	var av atomic.Value
	fmt.Println(av.Load())
	av.Store(1)
	try("av type", func() any { av.Store("s"); return 0 })
	try("av nil", func() any { av.Store(nil); return 0 })
	fmt.Println(av.Swap(2), av.CompareAndSwap(2, 3), av.Load())
	var ai atomic.Int32
	ai.Store(2147483647)
	fmt.Println(ai.Add(1), ai.And(0), ai.Or(5), ai.Load(), ai.CompareAndSwap(5, 6), ai.Swap(1))
	var ap atomic.Pointer[ev]
	fmt.Println(ap.Load() == nil, ap.CompareAndSwap(nil, &e), ap.Load().n)
	var ab atomic.Bool
	fmt.Println(ab.Swap(true), ab.Load())
	var au atomic.Uint32
	fmt.Println(au.Add(^uint32(0)))
	// context
	ctx, cancel := context.WithCancel(context.WithValue(context.Background(), key(1), "v"))
	fmt.Println(ctx.Value(key(1)), ctx.Value(1), ctx.Err(), ctx)
	cancel()
	cancel()
	<-ctx.Done()
	fmt.Println(ctx.Err(), context.Cause(ctx))
	c2, cf2 := context.WithCancelCause(context.Background())
	c3, cf3 := context.WithTimeout(MyCtx{c2}, time.Hour)
	defer cf3()
	cf2(errors.New("why"))
	<-c3.Done()
	fmt.Println(c3.Err(), context.Cause(c3), context.Cause(c2))
	c4, cf4 := context.WithTimeout(context.Background(), time.Millisecond)
	defer cf4()
	<-c4.Done()
	var to interface{ Timeout() bool }
	fmt.Println(c4.Err(), errors.Is(c4.Err(), context.DeadlineExceeded), errors.As(c4.Err(), &to) && to.Timeout(), c4.Err() == context.DeadlineExceeded)
	try("ctx nil key", func() any { return context.WithValue(ctx, nil, 1) })
	try("ctx uncmp key", func() any { return context.WithValue(ctx, []int{}, 1) })
	try("ctx nil parent", func() any { c, _ := context.WithCancel(nil); return c })
	stop := context.AfterFunc(ctx, func() {})
	fmt.Println(stop(), context.WithoutCancel(ctx).Err(), context.WithoutCancel(ctx).Value(key(1)))
	fmt.Println(c2, context.TODO())
	tm := time.NewTimer(time.Hour)
	fmt.Println(tm.Stop(), tm.Stop(), tm.Reset(time.Nanosecond))
	<-tm.C
	tk := time.NewTicker(time.Millisecond)
	<-tk.C
	<-tk.C
	tk.Stop()
	select {
	case <-time.After(2 * time.Millisecond):
		fmt.Println("after")
	}
	cond := sync.NewCond(&sync.Mutex{})
	ready := false
	go func() { cond.L.Lock(); ready = true; cond.L.Unlock(); cond.Broadcast() }()
	cond.L.Lock()
	for !ready {
		cond.Wait()
	}
	cond.L.Unlock()
	fmt.Println("ready")
	zc := make(chan struct{}, 1<<20)
	zc <- struct{}{}
	fmt.Println(len(zc), cap(zc))
	ea := make(chan error, 1)
	ea <- nil
	er, ok := <-ea
	fmt.Println(er == nil, ok)
}
