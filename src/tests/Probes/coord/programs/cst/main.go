package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
)

func names(skip int) (out []string) {
	pcs := make([]uintptr, 32)
	n := runtime.Callers(skip+2, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	for {
		f, more := frames.Next()
		out = append(out, fmt.Sprintf("%s more=%t", f.Function, more))
		if !more {
			break
		}
	}
	return out
}

// callerStack is go.uber.org/fx's: it leaves the last frame out.
func callerStack(skip, depth int) (out []string) {
	pcs := make([]uintptr, depth)
	n := runtime.Callers(skip+2, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	for f, more := frames.Next(); more; f, more = frames.Next() {
		out = append(out, f.Function)
	}
	return out
}

func New() []string { return callerStack(1, 8) }

var atInit = names(0)

func init() { fmt.Println("init", names(0)) }

type T struct{}

func (T) M() []string { return names(0) }

func (*T) P() []string { return names(1) }

func short() (out []bool) {
	for i := 0; i < 8; i++ {
		_, _, _, ok := runtime.Caller(i)
		out = append(out, ok)
	}
	return out
}

func main() {
	fmt.Println("var", atInit)
	fmt.Println("main", names(0))
	fmt.Println("main, one up", names(1), names(2), names(3))
	fmt.Println("fx.New from main", New())
	fmt.Println("methods", T{}.M(), (&T{}).P())
	func() { fmt.Println("literal", names(0)) }()
	fmt.Println("Caller", short())
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		fmt.Println("goroutine", names(0), New())
	}()
	wg.Wait()
	func() {
		defer func() {
			fmt.Println("recovered", recover(), names(0))
		}()
		panic("x")
	}()
	s := string(debug.Stack())
	fmt.Println(strings.Count(s, "main.main()"), strings.Contains(s, "runtime.main"), strings.Contains(s, "goexit"))
}
