package main

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

// What a finalizer may do with its own object's finalizer.

var (
	mu  sync.Mutex
	log []string
)

func say(s string) {
	mu.Lock()
	log = append(log, s)
	mu.Unlock()
}

func said() int {
	mu.Lock()
	defer mu.Unlock()
	return len(log)
}

func wait(done func() bool) {
	for i := 0; i < 400 && !done(); i++ {
		runtime.GC()
		time.Sleep(3 * time.Millisecond)
	}
}

func show(what string) {
	for i := 0; i < 6; i++ { // time for one more than expected
		runtime.GC()
		time.Sleep(3 * time.Millisecond)
	}
	mu.Lock()
	fmt.Println(what+":", log)
	log = nil
	mu.Unlock()
}

// tick is told of every collection, as the memory tuners of gopkg and TiDB are.
type tick struct {
	count atomic.Int64
	limit int64
	pad   [2]int
}

func (t *tick) ran() {
	if t.count.Add(1) < t.limit {
		runtime.SetFinalizer(t, (*tick).ran)
	}
	say(fmt.Sprint("ran ", t.count.Load()))
}

type node struct {
	id   int
	next *node
}

var kept *node

func main() {
	func() { runtime.SetFinalizer(&tick{limit: 4}, (*tick).ran) }()
	wait(func() bool { return said() == 4 })
	show("sets itself again")

	func() {
		n := &node{id: 1, next: &node{}}
		runtime.SetFinalizer(n, func(n *node) {
			runtime.SetFinalizer(n, func(n *node) { say(fmt.Sprint("second ", n.id)) })
			say(fmt.Sprint("first ", n.id))
		})
	}()
	wait(func() bool { return said() == 2 })
	show("sets another one")

	func() {
		n := &node{id: 2, next: &node{}}
		runtime.AddCleanup(n, func(s string) { say(s) }, "cleanup")
		runtime.SetFinalizer(n, func(n *node) {
			runtime.SetFinalizer(n, func(n *node) { say("second") })
			say("first")
		})
	}()
	wait(func() bool { return said() == 3 })
	show("another one, with a cleanup")

	func() {
		n := &node{id: 3, next: &node{}}
		runtime.AddCleanup(n, func(s string) { say(s) }, "cleanup")
		runtime.SetFinalizer(n, func(n *node) {
			runtime.SetFinalizer(n, nil) // as os.File's Close does
			say("cleared")
		})
	}()
	wait(func() bool { return said() == 2 })
	show("clears itself, with a cleanup")

	func() {
		n := &node{id: 4, next: &node{}}
		runtime.SetFinalizer(n, func(n *node) { kept = n; say("kept") })
	}()
	wait(func() bool { return said() == 1 })
	runtime.SetFinalizer(kept, func(n *node) { say(fmt.Sprint("later ", n.id)) })
	runtime.GC()
	fmt.Println("kept object still has", kept.id)
	kept = nil
	wait(func() bool { return said() == 2 })
	show("set later on an object that its finalizer kept")

	func() {
		n := &node{id: 5, next: &node{}}
		runtime.SetFinalizer(n, func(n *node) { say("one"); kept = n })
	}()
	wait(func() bool { return said() == 1 })
	runtime.SetFinalizer(kept, nil)
	runtime.AddCleanup(kept, func(s string) { say(s) }, "cleanup")
	kept = nil
	wait(func() bool { return said() == 2 })
	show("a cleanup on an object that its finalizer kept")
}
