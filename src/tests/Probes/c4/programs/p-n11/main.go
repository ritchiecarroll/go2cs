package main

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

type msg struct {
	id    int
	reply chan string
}
type Stage func(<-chan int) <-chan int

func gen(n int) <-chan int {
	c := make(chan int)
	go func() {
		defer close(c)
		for i := range n {
			c <- i
		}
	}()
	return c
}
func sq(in <-chan int) <-chan int {
	o := make(chan int, 1)
	go func() {
		for v := range in {
			o <- v * v
		}
		close(o)
	}()
	return o
}
func pipe(in <-chan int, st ...Stage) <-chan int {
	for _, s := range st {
		in = s(in)
	}
	return in
}
func try(n string, f func()) {
	defer func() { r := recover(); _, re := r.(runtime.Error); fmt.Println(n, "=>", r, re) }()
	f()
}

type key struct{}
type key2 string

func side(s string) int { fmt.Print(s, " "); return 1 }

func main() {
	s := 0
	for v := range pipe(gen(5), sq, sq) {
		s += v
	}
	fmt.Println(s)
	req := make(chan msg)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for m := range req {
			m.reply <- fmt.Sprint("r", m.id)
		}
	}()
	for i := range 3 {
		m := msg{i, make(chan string)}
		req <- m
		fmt.Print(<-m.reply, " ")
	}
	close(req)
	<-done
	_, ok := <-done
	fmt.Println(ok)
	a, b := make(chan int, 2), make(chan int, 2)
	a <- 1
	a <- 2
	b <- 3
	close(a)
	close(b)
	n, tot := 0, 0
	for a != nil || b != nil {
		select {
		case v, ok := <-a:
			if !ok {
				a = nil
				continue
			}
			tot += v
		case v, ok := <-b:
			if !ok {
				b = nil
				break
			}
			tot += v * 10
		}
		n++
	}
	fmt.Println(n >= 3, tot)
	c := make(chan int, 1)
loop:
	for i := 0; ; i++ {
		select {
		case c <- i:
			if i > 3 {
				break loop
			}
		case v := <-c:
			if v >= 2 {
				fmt.Println("got", v)
				break loop
			}
			continue loop
		}
	}
	var arr [2]int
	m := map[string]int{}
	d := make(chan int, 4)
	d <- 5
	d <- 6
	d <- 7
	select {
	case arr[side("idx")] = <-d:
	}
	var ok2 bool
	select {
	case m["k"], ok2 = <-d:
	default:
	}
	fmt.Println(arr, m, ok2, len(d), cap(d))
	var nc chan int
	select {
	case nc <- side("nilsend"):
	case d <- side("send"):
	}
	fmt.Println(len(d))
	select {
	case v := <-nc:
		fmt.Println(v)
	default:
		fmt.Println("default", len(nc), cap(nc))
	}
	try("close nil", func() { close(nc) })
	try("close twice", func() { x := make(chan int); close(x); close(x) })
	try("send closed", func() { x := make(chan int, 1); close(x); x <- 1 })
	try("select send closed", func() {
		x := make(chan int, 1)
		close(x)
		select {
		case x <- 1:
		default:
		}
	})
	x := make(chan int, 3)
	x <- 1
	x <- 2
	close(x)
	v1, o1 := <-x
	v2, o2 := <-x
	v3, o3 := <-x
	fmt.Println(v1, o1, v2, o2, v3, o3, len(x), <-x+1, -<-x)
	cc := make(chan chan int, 1)
	ci := make(chan int, 1)
	cc <- ci
	(<-cc) <- 9
	fmt.Println(<-ci)
	fc := make(chan func() int, 1)
	fc <- func() int { return 4 }
	fmt.Println((<-fc)())
	ctx, cancel := context.WithCancelCause(context.WithValue(context.Background(), key{}, "v"))
	ctx2, c2 := context.WithTimeout(ctx, time.Hour)
	defer c2()
	fmt.Println(ctx2.Value(key{}), ctx2.Value(key2("x")), ctx2.Err(), context.Cause(ctx2))
	stop := context.AfterFunc(ctx2, func() {})
	cancel(errors.New("why"))
	<-ctx2.Done()
	fmt.Println(ctx2.Err(), context.Cause(ctx2), errors.Is(ctx2.Err(), context.Canceled), stop())
	c3, c33 := context.WithDeadline(context.Background(), time.Now().Add(-1))
	defer c33()
	var te interface{ Timeout() bool }
	fmt.Println(c3.Err(), errors.As(c3.Err(), &te), errors.Is(c3.Err(), context.DeadlineExceeded))
	fmt.Println(context.Background(), context.TODO(), context.WithValue(context.Background(), key2("a"), 1), context.WithoutCancel(ctx).Err())
	var once sync.Once
	for i := range 3 {
		once.Do(func() { fmt.Println("once", i) })
	}
	var o4 sync.Once
	try("once panic", func() { o4.Do(func() { panic("p") }) })
	o4.Do(func() { fmt.Println("never") })
	ov := sync.OnceValues(func() (int, error) { fmt.Println("compute"); return 1, errors.New("e") })
	ov()
	fmt.Println(ov())
	of := sync.OnceFunc(func() { panic("of") })
	try("of1", of)
	try("of2", of)
	var wg sync.WaitGroup
	var at atomic.Int32
	var mu sync.RWMutex
	sm := map[int]int{}
	for i := range 50 {
		wg.Go(func() {
			at.Add(int32(i))
			mu.Lock()
			defer mu.Unlock()
			sm[i%5]++
		})
	}
	wg.Wait()
	fmt.Println(at.Load(), sm, mu.TryLock(), mu.TryRLock())
	mu.Unlock()
	try("wg neg", func() { var w sync.WaitGroup; w.Done() })
	var ap atomic.Pointer[msg]
	fmt.Println(ap.Load() == nil, ap.CompareAndSwap(nil, &msg{id: 3}), ap.Load().id, ap.Swap(nil).id)
	var au atomic.Uint32
	fmt.Println(au.Add(^uint32(0)), au.And(0xf0), au.Or(1), au.Load())
	var av atomic.Value
	av.Store(1)
	try("av type", func() { av.Store("s") })
	try("av nil", func() { av.Store(nil) })
	cond := sync.NewCond(&sync.Mutex{})
	ready := false
	go func() { cond.L.Lock(); ready = true; cond.L.Unlock(); cond.Broadcast() }()
	cond.L.Lock()
	for !ready {
		cond.Wait()
	}
	cond.L.Unlock()
	pool := sync.Pool{New: func() any { return "new" }}
	fmt.Println(pool.Get(), (&sync.Pool{}).Get())
	tm := time.NewTimer(time.Hour)
	fmt.Println(tm.Stop(), tm.Stop(), tm.Reset(time.Millisecond))
	<-tm.C
	select {
	case <-time.After(2 * time.Millisecond):
		fmt.Println("after")
	case <-nc:
	}
	res := make(chan error, 1)
	go func() {
		defer func() { res <- fmt.Errorf("rec: %v", recover()) }()
		var p *msg
		p.id++
	}()
	fmt.Println(<-res)
	go func() { defer close(res); defer fmt.Println("goexit defer"); runtime.Goexit(); fmt.Println("no") }()
	_, ok = <-res
	fmt.Println(ok)
}
