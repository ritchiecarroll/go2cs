package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
)

func show(name string, skip int) {
	pcs := make([]uintptr, 32)
	n := runtime.Callers(skip, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	fmt.Print(name, ":")
	for {
		f, more := frames.Next()
		fmt.Print(" ", f.Function, " ", more)
		if !more {
			break
		}
	}
	fmt.Println()
}

type T struct{}

func (T) M() { show("method", 2) }

var _ = func() int { show("var", 2); return 0 }()

func init() { show("init", 2) }

func main() {
	show("main", 2)
	T{}.M()
	done := make(chan bool)
	go func() { show("goroutine", 2); done <- true }()
	<-done
	go T{}.M()
	func() {
		defer func() { recover(); show("deferred", 2) }()
		panic("x")
	}()
	for skip := 0; skip < 6; skip++ {
		pc, _, line, ok := runtime.Caller(skip)
		fn := runtime.FuncForPC(pc)
		if !ok {
			fmt.Println(skip, ok, pc, line)
			continue
		}
		fmt.Println(skip, fn.Name(), ok)
	}
	s := string(debug.Stack())
	fmt.Println(strings.Count(s, "\n"), strings.Contains(s, "runtime.main"))
	pcs := make([]uintptr, 32)
	fmt.Println(runtime.Callers(0, pcs), runtime.Callers(5, pcs))
}
