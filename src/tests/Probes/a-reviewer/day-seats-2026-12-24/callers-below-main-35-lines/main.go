// What runtime.Caller and runtime.Callers answer at and beneath main.main.
package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"cb1/lg"
	"cb1/other"
)

type T struct{}

func (T) walk() string   { return other.Walk() }
func (*T) pwalk() string { return other.Walk() }

var atInit = other.Walk()

var inInit string

func init() { inInit = other.Walk() }

func helper() string { return other.Walk() }

func nested(n int) string {
	if n == 0 {
		return other.Walk()
	}
	return nested(n - 1)
}

// callerBySkip asks runtime.Caller from here upward until it says no.
func callerBySkip() string {
	s := ""
	for skip := 0; skip < 12; skip++ {
		pc, file, line, ok := runtime.Caller(skip)
		if !ok {
			return s + fmt.Sprint(" stop at ", skip)
		}
		if i := strings.LastIndex(file, "/"); i >= 0 {
			file = file[i+1:]
		}
		if !strings.HasPrefix(file, "main") {
			line = 0
		}
		s += fmt.Sprintf(" %d=%s@%s:%d", skip, runtime.FuncForPC(pc).Name(), file, line)
	}
	return s
}

// printed names the functions of a printed stack.
func printed() string {
	var out []string
	for _, l := range strings.Split(string(debug.Stack()), "\n") {
		if l == "" || strings.HasPrefix(l, "\t") || strings.HasPrefix(l, "goroutine ") {
			continue
		}
		if i := strings.LastIndex(l, "("); i >= 0 {
			l = l[:i]
		}
		out = append(out, l)
	}
	return strings.Join(out, " < ")
}

var depth int

func again() { main() }

func main() {
	switch depth {
	case 1:
		depth = 0
		fmt.Println("20", other.Walk())
		fmt.Println("21", lg.Info("recursive"))
		return
	case 2:
		depth = 0
		fmt.Println("22", other.Walk())
		fmt.Println("23", lg.Info("go main"), callerBySkip())
		done <- true
		return
	}
	fmt.Println("01", atInit)
	fmt.Println("02", inInit)
	fmt.Println("03", other.Walk())
	fmt.Println("04", helper())
	fmt.Println("05", nested(3))
	fmt.Println("06", T{}.walk(), "|", (&T{}).pwalk())
	fmt.Println("07", func() string { return other.Walk() }())
	fmt.Println("08", other.Run())
	fmt.Println("09", lg.Info("in main"))
	fmt.Println("10", func() string { return lg.Info("in a literal") }(), "|", helperLog())
	// runtime.Caller by skip, here in main and one call down.
	s := ""
	for skip := 0; skip < 12; skip++ {
		pc, file, line, ok := runtime.Caller(skip)
		if !ok {
			s += fmt.Sprint(" stop at ", skip)
			break
		}
		if i := strings.LastIndex(file, "/"); i >= 0 {
			file = file[i+1:]
		}
		if !strings.HasPrefix(file, "main") {
			line = 0
		}
		s += fmt.Sprintf(" %d=%s@%s:%d", skip, runtime.FuncForPC(pc).Name(), file, line)
	}
	fmt.Println("11", s)
	fmt.Println("12", callerBySkip())
	// Callers into slices of every length, with every skip.
	s = ""
	for size := 0; size <= 6; size++ {
		for skip := 0; skip <= 6; skip++ {
			pc := make([]uintptr, size)
			n := runtime.Callers(skip, pc)
			last := "-"
			if n > 0 {
				f, _ := runtime.CallersFrames(pc[n-1 : n]).Next()
				last = f.Function
			}
			s += fmt.Sprintf(" %d/%d:%d %s", size, skip, n, last)
		}
		s += "\n  "
	}
	fmt.Println("13", s)
	// The loop that stops when more is false, and the one that does not.
	pc := make([]uintptr, 16)
	n := runtime.Callers(0, pc)
	fs := runtime.CallersFrames(pc[:n])
	s = ""
	for f, more := fs.Next(); more; f, more = fs.Next() {
		s += f.Function + " "
	}
	fs = runtime.CallersFrames(pc[:n])
	s += "|"
	for {
		f, more := fs.Next()
		s += fmt.Sprint(" ", f.Function, " ", f.Line > 0, " ", f.Func != nil, " ", f.Entry != 0)
		if !more {
			break
		}
	}
	fmt.Println("14", n, s)
	fmt.Println("15", printed())
	// From goroutines.
	var wg sync.WaitGroup
	res := make([]string, 3)
	wg.Add(1)
	go func() {
		defer wg.Done()
		res[0] = other.Walk() + " | " + lg.Info("goroutine") + " |" + callerBySkip()
		var in sync.WaitGroup
		in.Add(1)
		go func() {
			defer in.Done()
			res[1] = helper()
		}()
		in.Wait()
	}()
	wg.Wait()
	wg.Add(1)
	go func() {
		defer wg.Done()
		res[2] = printed()
	}()
	wg.Wait()
	fmt.Println("16", res[0])
	fmt.Println("17", res[1], "|", res[2])
	// After this goroutine has waited: a channel, a sleep, a lock.
	ch := make(chan int)
	go func() { time.Sleep(20 * time.Millisecond); ch <- 1 }()
	<-ch
	fmt.Println("18", other.Walk(), "|", helper(), "|", lg.Info("after a wait"))
	time.Sleep(10 * time.Millisecond)
	var mu sync.Mutex
	mu.Lock()
	go func() { time.Sleep(10 * time.Millisecond); mu.Unlock() }()
	mu.Lock()
	fmt.Println("19", other.Walk(), "|", callerBySkip())
	// main once more: called by a function, and as a goroutine.
	depth = 1
	again()
	depth = 2
	go main()
	<-done
	// A range-over-func body, a deferred call after a panic, and the last one before os.Exit.
	for i := range func(yield func(int) bool) { yield(1) } {
		fmt.Println("24", i, other.Walk(), "|", lg.Info("loop body"))
	}
	func() {
		defer func() {
			recover()
			fmt.Println("25", other.Walk())
		}()
		var m map[int]int
		m[1] = 1
	}()
	defer func() {
		r := recover()
		fmt.Println("26", r, other.Walk(), "|", lg.Info("deferred in main"), "|", callerBySkip())
		fmt.Println("27", printed())
		defer func() {
			fmt.Println("28", other.Walk())
			os.Exit(3)
		}()
	}()
	var p *T
	_ = *p
}

var done = make(chan bool)

func helperLog() string { return lg.Info("in a helper") }
