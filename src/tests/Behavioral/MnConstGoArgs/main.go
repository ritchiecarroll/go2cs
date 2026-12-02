package main

import (
	"fmt"
	"sort"
	"time"
)

// M:N scheduler, experimental and opt-in (GoTwins=true to build, GO2CS_MN=1 to run); inert otherwise.
//
// A go statement whose call takes a CONSTANT argument that is not a bare name or literal: `go worker(gate,
// time.Second, out)`, `go worker(gate, 2*time.Millisecond, out)`, and the string constants `go labeled(gate,
// time.RFC3339, out)` (a ref readonly accessor in the standard library) and `go labeled(gate, prefix+"x", out)` (a
// static readonly field here). The converter keeps such a constant inside a
// wrapper literal over the call, and the generator has to see that the wrapper captures nothing but constants to
// launch the worker's twin. A third go statement passes a variable, which the converter hands to goǃ itself: it
// launches the twin whatever the wrapper rule says, so it is the row's control.
//
// Each worker parks on a gate (so it is a twin) and then says whether it runs on the scheduler. Under Go the hook is
// nil and every line reads true; hand_impl.cs sets it, so under GO2CS_MN=1 a worker launched plain, on a thread of
// its own, reads false. In default mode no goroutine is on the scheduler and the hook reads true.

var onScheduler func() bool

func scheduled() bool {
	if onScheduler == nil {
		return true
	}

	return onScheduler()
}

const prefix = "label-"

func labeled(gate chan struct{}, s string, out chan<- string) {
	<-gate
	out <- fmt.Sprintf("%s on the scheduler: %v", s, scheduled())
}

func worker(gate chan struct{}, d time.Duration, out chan<- string) {
	<-gate
	out <- fmt.Sprintf("%v on the scheduler: %v", d, scheduled())
}

func main() {
	gate := make(chan struct{})
	out := make(chan string)
	d := 3 * time.Millisecond

	go worker(gate, time.Second, out)
	go worker(gate, 2*time.Millisecond, out)
	go worker(gate, d, out)
	go labeled(gate, time.RFC3339, out)
	go labeled(gate, prefix+"x", out)

	close(gate)

	lines := []string{<-out, <-out, <-out, <-out, <-out}
	sort.Strings(lines)

	for _, line := range lines {
		fmt.Println(line)
	}
}
