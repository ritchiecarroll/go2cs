// CallersBelowMain reads the frames beneath main.main. runtime.main calls main.main, and runtime.goexit stands beneath
// that. A walk that ended at main.main answered `more` false for it, so a loop that stops there, as logrus' search for the
// caller of a log call does, never looked at main.main.
package main

import (
	"fmt"
	"path"
	"runtime"
	"runtime/debug"
	"strings"
)

func frames(skip int) (names []string) {
	pcs := make([]uintptr, 32)
	walk := runtime.CallersFrames(pcs[:runtime.Callers(skip+2, pcs)])

	for {
		frame, more := walk.Next()

		if strings.HasPrefix(frame.Function, "runtime.") {
			names = append(names, fmt.Sprintf("%s %s:%d", frame.Function, path.Base(strings.Replace(frame.File, "asm_arm64", "asm_amd64", 1)), lineOf(frame)))
		} else {
			names = append(names, frame.Function)
		}

		if !more {
			return names
		}
	}
}

// lineOf leaves out goexit's line, which is each architecture's own.
func lineOf(frame runtime.Frame) int {
	if frame.Function == "runtime.goexit" {
		return 0
	}

	return frame.Line
}

// caller is logrus' search: the first function outside a set, among the frames that have another one beneath them.
func caller(own ...string) string {
	pcs := make([]uintptr, 25)
	walk := runtime.CallersFrames(pcs[:runtime.Callers(1, pcs)])

next:
	for frame, more := walk.Next(); more; frame, more = walk.Next() {
		for _, name := range own {
			if frame.Function == name {
				continue next
			}
		}

		return frame.Function
	}

	return "none"
}

func log() string { return caller("runtime.Callers", "main.caller", "main.log") }

func helper() string { return log() }

type logger struct{}

func (logger) frames() []string { return frames(0) }

var atInit = frames(0)

func main() {
	fmt.Println(log(), helper())
	fmt.Println(frames(0))
	fmt.Println(logger{}.frames())
	fmt.Println(atInit)

	done := make(chan []string)
	go func() { done <- append(frames(0), log()) }()
	fmt.Println(<-done)

	func() {
		defer func() {
			recover()
			names := frames(0)
			fmt.Println(names[0], names[len(names)-3:], log())
		}()

		panic("x")
	}()

	for skip := range 5 {
		pc, _, _, ok := runtime.Caller(skip)
		name := "none"

		if ok {
			name = runtime.FuncForPC(pc).Name()
		}

		fmt.Println(skip, ok, name)
	}

	pcs := make([]uintptr, 32)
	fmt.Println(runtime.Callers(0, pcs), runtime.Callers(1, pcs[:2]), runtime.Callers(3, pcs), runtime.Callers(9, pcs))

	// A printed stack ends at main.main.
	stack := strings.Split(strings.TrimSpace(string(debug.Stack())), "\n")
	fmt.Println(stack[len(stack)-2], strings.Contains(string(debug.Stack()), "runtime.main"))
}
