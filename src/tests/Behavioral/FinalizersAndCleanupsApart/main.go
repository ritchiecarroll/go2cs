package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sync/atomic"
	"time"
)

// Guards the goroutines that finalizers and cleanups run on. Go runs all finalizers on one goroutine and
// the cleanups on others, up to GOMAXPROCS/4 and at least one. So a finalizer that waits stops no cleanup,
// and a cleanup that waits stops no finalizer: go2cs 1.26.12.3 ran them all on one. runtime.Goexit in one
// of them runs its deferred calls and ends the goroutine: with the only one, no later finalizer runs, and
// the cleanups go on, and the other way round.
//
// The program runs itself again for each case.

type obj struct{ s [8]int }

var finalized, cleaned atomic.Int64

//go:noinline
func register(n int) {
	for i := 0; i < n; i++ {
		runtime.SetFinalizer(&obj{}, func(*obj) { finalized.Add(1) })
		runtime.AddCleanup(&obj{}, func(int) { cleaned.Add(1) }, 1)
	}
}

//go:noinline
func finalizer(f func()) { runtime.SetFinalizer(&obj{}, func(*obj) { f() }) }

//go:noinline
func cleanup(f func()) { runtime.AddCleanup(&obj{}, func(f func()) { f() }, f) }

func collect(done func() bool) bool {
	for i := 0; i < 200 && !done(); i++ {
		runtime.GC()
		time.Sleep(time.Millisecond)
	}
	return done()
}

func ends() {
	defer fmt.Println("deferred")
	runtime.Goexit()
}

func child(how string) {
	runtime.GOMAXPROCS(4)
	c := make(chan string)
	var got atomic.Value
	wait := func() { got.Store(<-c) }
	send := func() { c <- "sent" }
	gotten := func() bool { return got.Load() != nil }
	some := func() { register(50); collect(func() bool { return finalized.Load() > 40 && cleaned.Load() > 40 }) }
	switch how {
	case "a finalizer waits for a cleanup":
		finalizer(wait)
		cleanup(send)
		fmt.Println(collect(gotten), got.Load())
	case "a cleanup waits for a finalizer":
		cleanup(wait)
		finalizer(send)
		fmt.Println(collect(gotten), got.Load())
	case "Goexit in a finalizer":
		finalizer(ends)
		collect(func() bool { return false })
		some()
		fmt.Println(finalized.Load(), cleaned.Load() > 40)
	case "Goexit in a cleanup":
		cleanup(ends)
		collect(func() bool { return false })
		some()
		fmt.Println(finalized.Load() > 40, cleaned.Load())
	}
	fmt.Println("goroutines", runtime.NumGoroutine())
}

func main() {
	if len(os.Args) > 1 {
		child(os.Args[1])
		return
	}
	self, err := os.Executable()
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, how := range []string{"a finalizer waits for a cleanup", "a cleanup waits for a finalizer",
		"Goexit in a finalizer", "Goexit in a cleanup"} {
		out, err := exec.Command(self, how).CombinedOutput()
		fmt.Printf("%s: %v\n%s", how, err, out)
	}
}
