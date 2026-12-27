// A finalizer ends its object's registration before it runs, so it can set itself on the object again: a program does so to be
// told of every collection. A cleanup on the object waits until no finalizer is left.
package main

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type obj struct {
	id   int
	next *obj
	arr  [4]int
}

var (
	mu    sync.Mutex
	trace []string
)

func note(s string) {
	mu.Lock()
	trace = append(trace, s)
	mu.Unlock()
}

func seen(n int) string {
	for range 400 {
		runtime.GC()
		time.Sleep(time.Millisecond)
		mu.Lock()
		k := len(trace)
		mu.Unlock()
		if k >= n {
			break
		}
	}
	for range 3 {
		runtime.GC()
		time.Sleep(time.Millisecond)
	}
	mu.Lock()
	defer mu.Unlock()
	s := strings.Join(trace, " ")
	trace = nil
	return s
}

// again sets itself until it has run three times: the form a program uses to be told of every collection.
func (o *obj) again() {
	o.id++
	note(fmt.Sprint("again", o.id))
	if o.id < 3 {
		runtime.SetFinalizer(o, (*obj).again)
	}
}

//go:noinline
func rearmed() { runtime.SetFinalizer(&obj{}, (*obj).again) }

//go:noinline
func other() {
	runtime.SetFinalizer(&obj{id: 1}, func(o *obj) {
		note("first")
		runtime.SetFinalizer(o, func(o *obj) { note("second") })
	})
}

// A cleanup runs once the object has no finalizer left.
//
//go:noinline
func withCleanup() {
	o := &obj{}
	runtime.AddCleanup(o, func(n int) { note(fmt.Sprint("cleanup", n)) }, 1)
	runtime.SetFinalizer(o, (*obj).again)
}

//go:noinline
func cleanupInside() {
	runtime.SetFinalizer(&obj{}, func(o *obj) {
		note("fin")
		runtime.AddCleanup(o, func(int) { note("late") }, 0)
	})
}

//go:noinline
func clearedInside() {
	o := &obj{}
	runtime.AddCleanup(o, func(int) { note("clean") }, 0)
	runtime.SetFinalizer(o, func(o *obj) {
		note("fin")
		runtime.SetFinalizer(o, nil)
	})
}

var back = make(chan *obj, 1)

//go:noinline
func revive() { runtime.SetFinalizer(&obj{id: 7}, func(o *obj) { note("back"); back <- o }) }

//go:noinline
func outside() {
	o := <-back
	runtime.SetFinalizer(o, func(o *obj) { note(fmt.Sprint("again from outside ", o.id)) })
}

// Two finalizers on one object at a time are still an error, and an interior pointer names the same object.
//
//go:noinline
func through() {
	o := &obj{}
	runtime.SetFinalizer(o, func(o *obj) {
		note("whole")
		o.arr[0] = 5
		runtime.SetFinalizer(o, func(o *obj) { note(fmt.Sprint("arr", o.arr[0])) })
	})
}

func many() int64 {
	var n atomic.Int64
	func() {
		for range 200 {
			o := &obj{}
			o.next = &obj{}
			var f func(*obj)
			f = func(o *obj) {
				n.Add(1)
				if o.id++; o.id < 4 {
					runtime.SetFinalizer(o, f)
				}
			}
			runtime.SetFinalizer(o, f)
			runtime.SetFinalizer(o.next, f)
		}
	}()
	for range 400 {
		runtime.GC()
		time.Sleep(time.Millisecond)
		if n.Load() >= 1600 {
			break
		}
	}
	return n.Load()
}

func main() {
	rearmed()
	fmt.Println(seen(3))
	other()
	fmt.Println(seen(2))
	withCleanup()
	fmt.Println(seen(4))
	cleanupInside()
	fmt.Println(seen(2))
	clearedInside()
	fmt.Println(seen(2))
	revive()
	fmt.Println(seen(1))
	outside()
	fmt.Println(seen(1))
	through()
	fmt.Println(seen(2))
	fmt.Println(many())
}
