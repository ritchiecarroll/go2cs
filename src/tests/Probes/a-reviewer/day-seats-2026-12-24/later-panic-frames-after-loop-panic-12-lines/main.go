// The frames a later, unrelated panic shows on a goroutine that recovered a panic from the body of a range-over-func
// loop before, or that runs after a goroutine left such a body by runtime.Goexit.
package main

import (
	"fmt"
	"iter"
	"runtime"
	"strings"
	"sync"
)

func seq(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		defer func() {}()
		for i := range n {
			if !yield(i) {
				return
			}
		}
	}
}

// guarded is an iterator that recovers what its loop body panics with.
func guarded(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		defer func() { recover() }()
		for i := range n {
			if !yield(i) {
				return
			}
		}
	}
}

// frames names the functions of this program on the stack, innermost first, with their lines.
func frames() string {
	pc := make([]uintptr, 64)
	n := runtime.Callers(2, pc)
	fs := runtime.CallersFrames(pc[:n])
	var out []string
	for {
		f, more := fs.Next()
		if strings.HasPrefix(f.Function, "main.") {
			out = append(out, fmt.Sprintf("%s:%d", strings.TrimPrefix(f.Function, "main."), f.Line))
		}
		if !more {
			break
		}
	}
	return strings.Join(out, " ")
}

func deep(n int) int {
	if n == 0 {
		var m map[string]int
		m["x"] = 1
	}
	return deep(n-1) + 1
}

// later panics three calls down and says which frames the deferred call sees while the panic is under way.
func later(tag string) (s string) {
	defer func() {
		r := recover()
		s = fmt.Sprint(tag, " [", frames(), "] ", r)
	}()
	deep(2)
	return "no panic"
}

func loopPanic(it iter.Seq[int]) (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = fmt.Sprint("recovered ", r, " [", frames(), "]")
		}
	}()
	for i := range it {
		if i == 1 {
			panic("body")
		}
	}
	return "loop ended"
}

func loopNested() (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = fmt.Sprint("recovered ", r, " [", frames(), "]")
		}
	}()
	for i := range seq(3) {
		for j := range seq(3) {
			if i == 1 && j == 2 {
				var p *int
				*p = 1
			}
		}
	}
	return "loop ended"
}

func loopGoexit() {
	for i := range seq(3) {
		if i == 1 {
			runtime.Goexit()
		}
	}
}

func main() {
	fmt.Println("01", later("first"))
	fmt.Println("02", loopPanic(seq(3)))
	fmt.Println("03", later("after a recovered body panic"))
	fmt.Println("04", loopPanic(guarded(3)))
	fmt.Println("05", later("after the iterator recovered it"))
	fmt.Println("06", loopNested())
	fmt.Println("07", later("after a nested one"))
	// One goroutine: the loop panic, then the unrelated one, three times over.
	done := make(chan string)
	go func() {
		s := ""
		for i := range 3 {
			s += fmt.Sprint(i, " ", loopPanic(seq(3)), " | ", later("same goroutine"), " | ")
		}
		done <- s
	}()
	fmt.Println("08", <-done)
	// Goroutines that leave the body by Goexit, each followed by one that panics on its own.
	same, lines := 0, map[string]int{}
	for range 200 {
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			loopGoexit()
		}()
		wg.Wait()
		res := make(chan string, 1)
		go func() { res <- later("after a Goexit") }()
		r := <-res
		lines[r]++
		if r == later("after a Goexit") {
			same++
		}
	}
	fmt.Println("09", same, len(lines))
	for l := range lines {
		fmt.Println("10", l)
	}
	// Many at once.
	var wg sync.WaitGroup
	var mu sync.Mutex
	got := map[string]int{}
	for i := range 64 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if i%2 == 0 {
				defer func() {
					mu.Lock()
					got["exit"]++
					mu.Unlock()
				}()
				loopGoexit()
			}
			a := loopPanic(seq(3))
			b := later("crowd")
			mu.Lock()
			got[a+" | "+b]++
			mu.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println("11", len(got), got["exit"])
	for l, n := range got {
		if l != "exit" {
			fmt.Println("12", n, l)
		}
	}
	// The last one is not recovered: the program ends with it.
	for i := range seq(2) {
		if i == 1 {
			deep(1)
		}
	}
}
