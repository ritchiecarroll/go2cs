package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
)

// The stack beneath an initializer and an init function: Go's own frames, runtime.main calling doInit, and nothing of what
// go2cs runs the initialization with. debug.Stack leaves the runtime's frames out.
func callers(skip, size int) string {
	pcs := make([]uintptr, size)
	n := runtime.Callers(skip, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	var names []string

	for {
		frame, more := frames.Next()
		names = append(names, frame.Function)

		if strings.HasPrefix(frame.Function, "runtime.") && frame.Function != "runtime.Callers" && frame.Function != "runtime.goexit" {
			names = append(names, fmt.Sprint(frame.File[strings.LastIndex(frame.File, "/")+1:], frame.Line))
		}

		if !more {
			return strings.Join(names, " ")
		}
	}
}

func stack() string {
	var names []string

	for _, line := range strings.Split(string(debug.Stack()), "\n")[1:] {
		if name, _, found := strings.Cut(line, "("); found && !strings.HasPrefix(line, "\t") {
			names = append(names, name)
		}
	}

	return strings.Join(names, " ")
}

type deep struct{ all, some, below string }

func (deep) read() deep { return deep{callers(1, 20), callers(2, 3), callers(5, 20)} }

var (
	fromVar     = callers(0, 20)
	fromMethod  = deep{}.read()
	fromLiteral = func() string { return callers(1, 20) }()
	stackOfVar  = stack()
	inGoroutine = func() string {
		c := make(chan string)
		go func() { c <- callers(1, 20) }()
		return <-c
	}()
)

var fromInit, stackOfInit string

func init() { fromInit, stackOfInit = callers(1, 20), stack() }

func stacks() {
	fmt.Println("var:", fromVar)
	fmt.Println("method:", fromMethod)
	fmt.Println("literal:", fromLiteral)
	fmt.Println("goroutine:", inGoroutine)
	fmt.Println("init:", fromInit)
	fmt.Println("stacks:", stackOfVar, "|", stackOfInit)
}
