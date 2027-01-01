// CallersFromDeepDown asks runtime.Callers for a few frames and for all, with little and much skipped, from stacks that are
// short, thousands of calls deep, a goroutine's, under a literal that a library calls, and in the handler of a panic. The
// converted runtime reads the top of the stack and goes on only when the answer needs more, so each answer here ends at
// another place of the stack.
package main

import (
	"fmt"
	"math"
	"path"
	"runtime"
	"sort"
	"strings"
	"sync"
)

// show prints the frames in order, with a run of equal ones on one line.
func show(where string, skip, room int) {
	pcs := make([]uintptr, room)
	n := runtime.Callers(skip, pcs)

	var lines []string
	last, times := "", 0

	flush := func() {
		if times > 1 {
			last = fmt.Sprintf("%s x%d", last, times)
		}
		if times > 0 {
			lines = append(lines, last)
		}
	}

	if n > 0 {
		for frames := runtime.CallersFrames(pcs[:n]); ; {
			frame, more := frames.Next()
			line := fmt.Sprintf("%s:%d", frame.Function, frame.Line)

			if strings.HasPrefix(frame.Function, "runtime.") {
				line = frame.Function // its line is the Go release's own
			} else if path.Base(frame.File) != "main.go" {
				line = frame.Function + " in " + path.Base(frame.File)
			}

			if line == last {
				times++
			} else {
				flush()
				last, times = line, 1
			}

			if !more {
				break
			}
		}
		flush()
	}

	fmt.Printf("%s, skip %d, room %d: %d frames: %s\n", where, skip, room, n, strings.Join(lines, " < "))
}

func look(where string) {
	for _, skip := range []int{0, 1, 2, 5, 13, 60, 900, 2400, 5000} {
		for _, room := range []int{1, 2, 7, 50, 4000} {
			show(where, skip, room)
		}
	}

	_, file, line, ok := runtime.Caller(1)
	fmt.Println(where, "caller:", path.Base(file), line, ok)
	_, _, _, ok = runtime.Caller(100000)
	fmt.Println(where, "caller beyond the stack:", ok)
}

func down(n int, bottom func()) int {
	if n == 0 {
		bottom()
		return 0
	}
	return down(n-1, bottom) + 1
}

func sorting(once func()) {
	data := []int{2, 1}
	done := false
	sort.Slice(data, func(i, j int) bool {
		if !done {
			done = true
			once()
		}
		return data[i] < data[j]
	})
}

func fail(n int) {
	defer func() {}()
	if n == 0 {
		panic("bottom")
	}
	fail(n - 1)
}

func handled(n int, handler func()) {
	defer func() {
		handler()
		fmt.Println("recovered:", recover())
	}()
	fail(n)
}

type walker struct{ depth int }

// Inlined, the literal would be named for the function it is inlined into.
//
//go:noinline
func (w *walker) Walk() { down(w.depth, func() { look("a method through an interface") }) }

func main() {
	look("plain")
	for _, skip := range []int{-1, -2, -1 << 62, math.MaxInt32, math.MaxInt64 - 1, math.MaxInt64} {
		show("plain", skip, 3)
		show("plain", skip, 2000)
		pc, _, _, ok := runtime.Caller(skip)
		fmt.Println("Caller", skip, runtime.FuncForPC(pc).Name(), ok)
	}
	down(2500, func() { look("2500 deep") })
	sorting(func() { look("a literal called by sort") })
	down(300, func() { sorting(func() { look("a literal called by sort, 300 deep") }) })

	for _, depth := range []int{0, 4, 60, 1500} {
		handled(depth, func() { look(fmt.Sprintf("a panic from %d deep", depth)) })
		handled(depth, func() {
			down(40, func() { look(fmt.Sprintf("a panic from %d deep, 40 calls into its handler", depth)) })
		})
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		down(20, func() { look("a goroutine") })
	}()
	wg.Wait()

	var w interface{ Walk() } = &walker{70}
	w.Walk()
}
