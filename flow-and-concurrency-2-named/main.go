// Second batch: copies of the sync types, what a go statement reads when it starts, deep recursion with and
// without defers, timers that fired unread, senders blocked on a channel that closes. -only=N runs one unit.
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type unit struct {
	name string
	f    func() string
}

type guarded struct {
	mu   sync.Mutex
	rw   sync.RWMutex
	once sync.Once
	cnt  atomic.Int64
	n    int
}

type tv struct{ n int }

func (t tv) send(c chan<- int)   { c <- t.n }
func (t *tv) sendp(c chan<- int) { c <- t.n }

func byValue(g guarded) bool { return g.mu.TryLock() }

func depth(n int) int {
	if n == 0 {
		return 0
	}
	return 1 + depth(n-1)
}

func depthDefer(n int, hits *int) (r int) {
	defer func() { *hits++ }()
	if n == 0 {
		return 0
	}
	return 1 + depthDefer(n-1, hits)
}

func depthPanic(n int, hits *int) int {
	defer func() { *hits++ }()
	if n == 0 {
		panic(errors.New("bottom"))
	}
	return 1 + depthPanic(n-1, hits)
}

func depthRecoverEach(n int) (r int) {
	defer func() {
		if e := recover(); e != nil {
			r = -n
			if n%2 == 0 {
				panic(e)
			}
		}
	}()
	if n == 0 {
		panic("bottom")
	}
	return 1 + depthRecoverEach(n-1)
}

func inGoroutine(f func() string) string {
	c := make(chan string)
	go func() { c <- f() }()
	return <-c
}

var units = []unit{
	{"copy of a zero struct with a mutex is independent", nil},
	{"copy of a locked mutex is locked", nil},
	{"mutexes in arrays, slices and maps", nil},
	{"copies of Once, atomics and RWMutex", nil},
	{"a struct with a mutex in a channel and a closure", nil},
	{"a go statement reads its arguments when it starts", nil},
	{"go with a method value and a value receiver", nil},
	{"senders blocked on a channel that closes", nil},
	{"recursion 10,000 deep, plain, with defers, with a panic", nil},
	{"recursion 10,000 deep in a goroutine", nil},
	{"a panic recovered and raised again at every second level, 200 deep", nil},
	{"recursion 100,000 deep, plain", nil},
	{"recursion 100,000 deep in a goroutine, with defers", nil},
	{"recursion 1,000,000 deep, plain", nil},
	{"a timer that fired unread, then Stop and Reset", nil},
	{"AfterFunc stopped before it fires, and two in order", nil},
	{"a ticker reset and stopped", nil},
	{"Sleep and After keep their order", nil},
	{"WaitGroup reused, Wait with no goroutines", nil},
	{"a thousand goroutines each wait on its own channel", nil},
	{"a ring of goroutines passes a token", nil},
}

func run(id int, u unit) {
	res := make(chan string, 1)
	go func() {
		defer func() {
			if e := recover(); e != nil {
				res <- fmt.Sprintf("ESCAPED %T %v", e, e)
			}
		}()
		res <- callUnit(id)
	}()
	select {
	case s := <-res:
		fmt.Printf("%05d %s | %s\n", id, u.name, s)
	case <-time.After(60 * time.Second):
		fmt.Printf("%05d %s | TIMEOUT\n", id, u.name)
	}
}

func main() {
	only := 0
	for _, a := range os.Args[1:] {
		if v, ok := strings.CutPrefix(a, "-only="); ok {
			only, _ = strconv.Atoi(v)
		}
	}
	for i, u := range units {
		if only == 0 || only == i+1 {
			run(i+1, u)
		}
	}
}

func unitBody1() string {
		var a guarded
		b := a
		a.mu.Lock()
		ok := b.mu.TryLock()
		p := &guarded{}
		q := *p
		p.mu.Lock()
		ok2 := q.mu.TryLock()
		return fmt.Sprint(ok, ok2)
	}

func unitBody2() string {
		var m1 sync.Mutex
		m1.Lock()
		m2 := m1
		a := m2.TryLock()
		m1.Unlock()
		b, c := m1.TryLock(), m2.TryLock()
		var g guarded
		free := byValue(g)
		g.mu.Lock()
		held := byValue(g)
		return fmt.Sprint(a, b, c, free, held)
	}

func unitBody3() string {
		var arr [3]sync.Mutex
		arr[0].Lock()
		a := arr[1].TryLock()
		s := make([]guarded, 2)
		s[0].mu.Lock()
		b := s[1].mu.TryLock()
		s2 := append([]guarded(nil), s...)
		c, d := s2[0].mu.TryLock(), s2[1].mu.TryLock()
		m := map[string]guarded{}
		v := m["x"]
		v.mu.Lock()
		w := m["x"]
		e := w.mu.TryLock()
		arr2 := arr
		f, g := arr2[0].TryLock(), arr2[2].TryLock()
		return fmt.Sprint(a, b, c, d, e, f, g)
	}

func unitBody4() string {
		var a guarded
		n := 0
		b := a
		a.once.Do(func() { n++ })
		b.once.Do(func() { n += 10 })
		c := a
		c.once.Do(func() { n += 100 })
		a.cnt.Add(5)
		d := a
		d.cnt.Add(1)
		a.rw.RLock()
		e := a
		w1 := e.rw.TryLock()
		var z guarded
		w2 := z.rw.TryLock()
		return fmt.Sprint(n, a.cnt.Load(), d.cnt.Load(), w1, w2)
	}

func unitBody5() string {
		c := make(chan guarded, 1)
		var g guarded
		g.mu.Lock()
		g.n = 7
		c <- g
		g.mu.Unlock()
		got := <-c
		f := func(x guarded) (bool, int) { return x.mu.TryLock(), x.n }
		a, n := f(got)
		b, _ := f(g)
		return fmt.Sprint(a, n, b)
	}

func unitBody6() string {
		c := make(chan int, 4)
		x := 1
		t := tv{1}
		p := &tv{1}
		var wg sync.WaitGroup
		wg.Add(4)
		go func(v int) { defer wg.Done(); c <- v }(x)
		gate := make(chan struct{})
		go func() { defer wg.Done(); <-gate; c <- x * 10 }()
		res := make(chan int, 2)
		go func() { defer wg.Done(); <-gate; t.send(res) }()
		_ = p
		go func(tt tv) { defer wg.Done(); tt.send(res) }(t)
		x = 2
		t.n = 5
		close(gate)
		wg.Wait()
		a, b := <-c, <-c
		if a > b {
			a, b = b, a
		}
		r1, r2 := <-res, <-res
		if r1 > r2 {
			r1, r2 = r2, r1
		}
		return fmt.Sprint(a, b, r1, r2)
	}

func unitBody7() string {
		t := tv{1}
		p := &tv{1}
		c1, c2, c3 := make(chan int, 1), make(chan int, 1), make(chan int, 1)
		gate := make(chan struct{})
		go t.send(c1)
		go func() { <-gate; p.sendp(c2) }()
		f := p.send
		t.n = 2
		p.n = 2
		close(gate)
		go f(c3)
		return fmt.Sprint(<-c1, <-c2, <-c3)
	}

func unitBody8() string {
		c := make(chan int)
		res := make(chan string, 3)
		var started sync.WaitGroup
		for range 3 {
			started.Add(1)
			go func() {
				defer func() { res <- fmt.Sprint(recover()) }()
				started.Done()
				c <- 1
			}()
		}
		started.Wait()
		time.Sleep(50 * time.Millisecond)
		close(c)
		return <-res + "," + <-res + "," + <-res
	}

func unitBody9() string {
		hits, hits2 := 0, 0
		a := depth(10000)
		b := depthDefer(10000, &hits)
		var e any
		func() {
			defer func() { e = recover() }()
			depthPanic(10000, &hits2)
		}()
		return fmt.Sprint(a, b, hits, hits2, e)
	}

func unitBody10() string {
		return inGoroutine(func() string {
			hits, hits2 := 0, 0
			a := depth(10000)
			b := depthDefer(10000, &hits)
			var e any
			func() {
				defer func() { e = recover() }()
				depthPanic(10000, &hits2)
			}()
			return fmt.Sprint(a, b, hits, hits2, e)
		})
	}

func unitBody11() string {
		return fmt.Sprint(depthRecoverEach(200), depthRecoverEach(7), depthRecoverEach(1))
	}

func unitBody12() string {
		return fmt.Sprint(depth(100000))
	}

func unitBody13() string {
		return inGoroutine(func() string {
			hits := 0
			return fmt.Sprint(depthDefer(100000, &hits), hits)
		})
	}

func unitBody14() string {
		return fmt.Sprint(depth(1000000))
	}

func unitBody15() string {
		t := time.NewTimer(5 * time.Millisecond)
		time.Sleep(80 * time.Millisecond)
		n := len(t.C)
		stopped := t.Stop()
		stale := "none"
		select {
		case <-t.C:
			stale = "stale value"
		default:
		}
		t.Reset(5 * time.Millisecond)
		time.Sleep(80 * time.Millisecond)
		r := t.Reset(time.Hour)
		stale2 := "none"
		select {
		case <-t.C:
			stale2 = "stale value"
		default:
		}
		return fmt.Sprint(n, cap(t.C), stopped, stale, r, stale2, t.Stop())
	}

func unitBody16() string {
		var n atomic.Int32
		af := time.AfterFunc(time.Hour, func() { n.Add(1) })
		s1 := af.Stop()
		s2 := af.Stop()
		var mu sync.Mutex
		var order []int
		done := make(chan struct{}, 2)
		for _, d := range []int{90, 10} {
			time.AfterFunc(time.Duration(d)*time.Millisecond, func() {
				mu.Lock()
				order = append(order, d)
				mu.Unlock()
				done <- struct{}{}
			})
		}
		<-done
		<-done
		return fmt.Sprint(s1, s2, n.Load(), order)
	}

func unitBody17() string {
		tk := time.NewTicker(time.Hour)
		tk.Reset(3 * time.Millisecond)
		<-tk.C
		<-tk.C
		tk.Stop()
		time.Sleep(30 * time.Millisecond)
		late := "none"
		select {
		case <-tk.C:
			late = "tick after stop"
		default:
		}
		return late
	}

func unitBody18() string {
		start := time.Now()
		time.Sleep(30 * time.Millisecond)
		a := time.Since(start) >= 30*time.Millisecond
		t0 := time.Now()
		<-time.After(20 * time.Millisecond)
		b := time.Since(t0) >= 20*time.Millisecond
		c := time.Since(start) < 5*time.Second
		return fmt.Sprint(a, b, c)
	}

func unitBody19() string {
		var wg sync.WaitGroup
		wg.Wait()
		total := 0
		var mu sync.Mutex
		for round := range 3 {
			for i := range 5 {
				wg.Go(func() {
					mu.Lock()
					total += round*10 + i
					mu.Unlock()
				})
			}
			wg.Wait()
		}
		return fmt.Sprint(total)
	}

func unitBody20() string {
		const n = 1000
		chans := make([]chan int, n)
		var wg sync.WaitGroup
		var sum atomic.Int64
		for i := range chans {
			chans[i] = make(chan int)
			wg.Go(func() { sum.Add(int64(<-chans[i])) })
		}
		for i, c := range chans {
			c <- i
		}
		wg.Wait()
		return fmt.Sprint(sum.Load())
	}

func unitBody21() string {
		const n = 200
		first := make(chan int)
		in := first
		for range n {
			out := make(chan int)
			go func(in <-chan int, out chan<- int) { out <- 1 + <-in }(in, out)
			in = out
		}
		first <- 0
		return fmt.Sprint(<-in)
	}

func callUnit(id int) string {
	switch id {
	case 1:
		return unitBody1()
	case 2:
		return unitBody2()
	case 3:
		return unitBody3()
	case 4:
		return unitBody4()
	case 5:
		return unitBody5()
	case 6:
		return unitBody6()
	case 7:
		return unitBody7()
	case 8:
		return unitBody8()
	case 9:
		return unitBody9()
	case 10:
		return unitBody10()
	case 11:
		return unitBody11()
	case 12:
		return unitBody12()
	case 13:
		return unitBody13()
	case 14:
		return unitBody14()
	case 15:
		return unitBody15()
	case 16:
		return unitBody16()
	case 17:
		return unitBody17()
	case 18:
		return unitBody18()
	case 19:
		return unitBody19()
	case 20:
		return unitBody20()
	case 21:
		return unitBody21()
	}
	return "none"
}
