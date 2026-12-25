// More of runtime.Goexit with a panic recovered further out: a loop over an iterator function, code like an errgroup
// whose deferred Done must run once, reflect.Call, a second Goexit, and what a panic without any Goexit costs
// (PJ_TIME=1). WU=<n> runs one unit. Units from 40 on end the program and run only when asked for alone.
package main

import (
	"fmt"
	"iter"
	"os"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type trace struct {
	mu sync.Mutex
	ev []string
}

func (t *trace) log(s string) {
	t.mu.Lock()
	t.ev = append(t.ev, s)
	t.mu.Unlock()
}

var only = -1
var count int

func unit(name string, body func(t *trace)) {
	count++
	if only >= 0 && only != count {
		return
	}
	if only < 0 && count >= 40 {
		return
	}
	t := &trace{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer t.log("goroutine's last defer")
		body(t)
		t.log("BODY RETURNED")
	}()
	<-done
	fmt.Printf("%03d %s: %s\n", count, name, strings.Join(t.ev, " > "))
}

func recoverHere(t *trace, who string) { t.log(who + " recovered " + fmt.Sprint(recover())) }

func seqOf(t *trace, n int, deferPanic bool, recovers bool) iter.Seq[int] {
	return func(yield func(int) bool) {
		defer t.log("seq's last defer")
		if recovers {
			defer recoverHere(t, "seq")
		}
		if deferPanic {
			defer panic("from seq's defer")
		}
		for i := 0; i < n; i++ {
			if !yield(i) {
				t.log("seq stopped")
				return
			}
		}
		t.log("SEQ FINISHED")
	}
}

// group is code like an errgroup: Go runs f in a goroutine whose deferred done must run exactly once.
type group struct {
	wg   sync.WaitGroup
	done atomic.Int32
}

func (g *group) Go(f func()) {
	g.wg.Add(1)
	go func() {
		defer func() {
			g.done.Add(1)
			g.wg.Done()
		}()
		f()
	}()
}

func main() {
	if s := os.Getenv("WU"); s != "" {
		only, _ = strconv.Atoi(s)
	}
	if os.Getenv("PJ_TIME") != "" {
		prices()
		return
	}

	unit("Goexit in a loop over an iterator", func(t *trace) {
		defer t.log("outer defer")
		for i := range seqOf(t, 3, false, false) {
			defer t.log(fmt.Sprint("body defer ", i))
			if i == 1 {
				runtime.Goexit()
			}
		}
		t.log("AFTER THE LOOP")
	})
	unit("Goexit in the loop, the iterator's defer panics, the caller recovers", func(t *trace) {
		func() {
			defer t.log("caller's later defer")
			defer recoverHere(t, "caller")
			for i := range seqOf(t, 3, true, false) {
				if i == 1 {
					runtime.Goexit()
				}
			}
			t.log("AFTER THE LOOP")
		}()
		t.log("CALLER'S CALLER CONTINUED")
	})
	unit("Goexit in the loop, the iterator's defer panics and the iterator recovers", func(t *trace) {
		func() {
			defer t.log("caller's defer")
			for i := range seqOf(t, 3, true, true) {
				if i == 1 {
					runtime.Goexit()
				}
			}
			t.log("AFTER THE LOOP")
		}()
		t.log("CALLER CONTINUED")
	})
	unit("Goexit in a nested loop over two iterators, the inner one's defer panics, recovered outside both", func(t *trace) {
		func() {
			defer recoverHere(t, "outside")
			for i := range seqOf(t, 2, false, false) {
				for j := range seqOf(t, 2, true, false) {
					if i == 0 && j == 1 {
						runtime.Goexit()
					}
				}
				t.log("OUTER BODY CONTINUED")
			}
			t.log("AFTER THE LOOPS")
		}()
		t.log("CALLER CONTINUED")
	})
	unit("control: a panic in the loop body, recovered by the caller, no Goexit", func(t *trace) {
		func() {
			defer recoverHere(t, "caller")
			for i := range seqOf(t, 3, false, false) {
				if i == 1 {
					panic("in the body")
				}
			}
		}()
		t.log("caller continued")
	})
	unit("control: the iterator's defer panics on a break, recovered by the caller, no Goexit", func(t *trace) {
		func() {
			defer recoverHere(t, "caller")
			for i := range seqOf(t, 3, true, false) {
				if i == 1 {
					break
				}
			}
			t.log("AFTER THE LOOP")
		}()
		t.log("caller continued")
	})
	unit("a group: every task exits with a defer's panic recovered further out, Done runs once each", func(t *trace) {
		var g group
		var continued atomic.Int32
		for i := 0; i < 20; i++ {
			g.Go(func() {
				func() {
					defer func() { recover() }()
					defer panic(i)
					runtime.Goexit()
				}()
				continued.Add(1)
			})
		}
		g.wg.Wait()
		t.log(fmt.Sprint("done ", g.done.Load(), ", continued ", continued.Load()))
	})
	unit("a group: Wait in a second goroutine sees the count reach zero once", func(t *trace) {
		var g group
		for i := 0; i < 5; i++ {
			g.Go(func() {
				defer func() { recover() }()
				func() {
					defer panic("task")
					runtime.Goexit()
				}()
			})
		}
		waited := make(chan struct{})
		go func() { g.wg.Wait(); close(waited) }()
		<-waited
		func() {
			defer func() { t.log(fmt.Sprint("a further Done: ", recover())) }()
			g.wg.Done()
		}()
	})
	unit("a goroutine that reflect.Call starts", func(t *trace) {
		done := make(chan struct{})
		reflect.ValueOf(func() {
			go func() {
				defer close(done)
				func() {
					defer recoverHere(t, "started by Call")
					defer panic("in it")
					runtime.Goexit()
				}()
				t.log("IT CONTINUED")
			}()
		}).Call(nil)
		<-done
	})
	unit("go with reflect's Call as the goroutine's function", func(t *trace) {
		done := make(chan struct{})
		f := reflect.ValueOf(func() {
			defer close(done)
			func() {
				defer recoverHere(t, "under Call")
				defer panic("in it")
				runtime.Goexit()
			}()
			t.log("IT CONTINUED")
		})
		go f.Call(nil)
		<-done
	})
	unit("a second Goexit in a deferred call after the recover", func(t *trace) {
		func() {
			defer t.log("last")
			defer runtime.Goexit()
			defer recoverHere(t, "outer")
			defer panic("p")
			runtime.Goexit()
		}()
		t.log("CALLER CONTINUED")
	})
	unit("a second Goexit in the deferred call that recovers", func(t *trace) {
		func() {
			defer t.log("last")
			defer func() {
				t.log("recovered " + fmt.Sprint(recover()))
				runtime.Goexit()
				t.log("AFTER THE SECOND GOEXIT")
			}()
			defer panic("p")
			runtime.Goexit()
		}()
		t.log("CALLER CONTINUED")
	})
	unit("a panic after the recover, in a later defer, recovered by the goroutine's caller frame", func(t *trace) {
		func() {
			defer recoverHere(t, "outermost")
			func() {
				defer panic("second, after the recover")
				defer recoverHere(t, "inner")
				defer panic("first")
				runtime.Goexit()
			}()
			t.log("MIDDLE CONTINUED")
		}()
		t.log("CALLER CONTINUED")
	})
	unit("a goroutine pool: workers exit this way, new ones take over", func(t *trace) {
		jobs := make(chan int)
		var wg sync.WaitGroup
		var did atomic.Int32
		var worker func()
		worker = func() {
			defer wg.Done()
			for j := range jobs {
				did.Add(1)
				if j%3 == 0 {
					wg.Add(1)
					go worker()
					func() {
						defer func() { recover() }()
						defer panic(j)
						runtime.Goexit()
					}()
				}
			}
		}
		wg.Add(2)
		go worker()
		go worker()
		for j := 1; j <= 30; j++ {
			jobs <- j
		}
		close(jobs)
		wg.Wait()
		t.log(fmt.Sprint("jobs done ", did.Load()))
	})
	unit("the number of goroutines afterwards", func(t *trace) {
		for i := 0; i < 100; i++ {
			done := make(chan struct{})
			go func() {
				defer close(done)
				defer func() { recover() }()
				defer panic(i)
				runtime.Goexit()
			}()
			<-done
		}
		time.Sleep(50 * time.Millisecond)
		// this unit's goroutine and main
		t.log(fmt.Sprint("goroutines ", runtime.NumGoroutine()))
	})

	for count < 39 {
		count++
	}
	unit("FATAL: after such exits main waits on a channel nobody sends to", func(t *trace) {
		for i := 0; i < 10; i++ {
			done := make(chan struct{})
			go func() {
				defer close(done)
				defer func() { recover() }()
				defer panic(i)
				runtime.Goexit()
			}()
			<-done
		}
		t.log("ten exited")
	})
	if only == 40 {
		fmt.Println("main waits")
		<-make(chan int)
	}
	unit("FATAL: main's Goexit with a defer's panic recovered further out, another goroutine still runs", func(t *trace) {
		t.log("asking main")
	})
	if only == 41 {
		go func() {
			time.Sleep(200 * time.Millisecond)
			fmt.Println("the other goroutine ran on and ends the program with 3")
			os.Exit(3)
		}()
		func() {
			defer fmt.Println("main's outer defer")
			defer func() { fmt.Println("main recovered", recover()) }()
			func() {
				defer panic("in main's defer")
				runtime.Goexit()
			}()
			fmt.Println("MAIN'S CALLER FRAME CONTINUED")
		}()
		fmt.Println("MAIN CONTINUED")
	}
	unit("FATAL: main's Goexit with a defer's panic recovered further out, nothing else runs", func(t *trace) {
		t.log("asking main")
	})
	if only == 42 {
		func() {
			defer fmt.Println("main's outer defer")
			defer func() { fmt.Println("main recovered", recover()) }()
			defer panic("in main's defer")
			runtime.Goexit()
		}()
		fmt.Println("MAIN CONTINUED")
	}
	fmt.Println("alive")
}

func prices() {
	n := 200000
	if s := os.Getenv("PJ_N"); s != "" {
		n, _ = strconv.Atoi(s)
	}
	price := func(label string, n int, f func()) {
		start := time.Now()
		for i := 0; i < n; i++ {
			f()
		}
		fmt.Printf("%s: %.1f\n", label, float64(time.Since(start).Nanoseconds())/float64(n))
	}
	sink := 0
	price("a call with a defer, no panic", n*10, func() {
		defer func() { sink++ }()
	})
	price("a call with a defer that calls recover, no panic", n*10, func() {
		defer func() { recover() }()
	})
	price("a panic recovered in the same function", n, func() {
		defer func() { recover() }()
		panic("p")
	})
	price("a panic recovered three deferring frames out", n, func() {
		defer func() { recover() }()
		func() {
			defer func() { sink++ }()
			func() {
				defer func() { sink++ }()
				panic("p")
			}()
		}()
	})
	price("a defer's panic recovered further out", n, func() {
		defer func() { recover() }()
		func() {
			defer panic("p")
		}()
	})
	price("a runtime error recovered", n, func() {
		defer func() { recover() }()
		var m map[int]int
		m[1] = 1
	})
	price("a goroutine that returns", n/10, func() {
		done := make(chan struct{})
		go func() { close(done) }()
		<-done
	})
	price("a goroutine that calls Goexit", n/10, func() {
		done := make(chan struct{})
		go func() { defer close(done); runtime.Goexit() }()
		<-done
	})
	price("a goroutine: Goexit, a defer's panic recovered further out", n/10, func() {
		done := make(chan struct{})
		go func() {
			defer close(done)
			defer func() { recover() }()
			defer panic("p")
			runtime.Goexit()
		}()
		<-done
	})
	_ = sink
}
