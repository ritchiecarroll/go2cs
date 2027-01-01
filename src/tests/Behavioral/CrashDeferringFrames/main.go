package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Guards the stack trace of a panic that ends the program when two or more of the running
// functions have a `defer`. Go prints every function of the crashing goroutine. A converted
// function with a defer catches the panic, runs its deferred calls and raises it again, and
// the report has to join the stretches of the trace between those catches (#59).
//
// A program cannot read its own crash report, so the program re-runs itself as a child that
// crashes and prints the panic line and the names of the program's functions from the child's
// stderr. Every function is //go:noinline, so both sides name the functions as declared.

var mu sync.Mutex

//go:noinline
func nothing() {}

//go:noinline
func low() {
	mu.Lock()
	defer mu.Unlock()
	panic("end")
}

//go:noinline
func mid() { low() }

//go:noinline
func two() {
	defer nothing()
	mid()
}

//go:noinline
func deep(n int) {
	defer nothing()
	if n == 0 {
		index(n)
	}
	deep(n - 1)
}

//go:noinline
func index(n int) {
	var s []int
	_ = s[n]
}

//go:noinline
func recursion() { deep(2) }

//go:noinline
func outer() {
	defer nothing()
	between()
}

//go:noinline
func between() { plain() }

//go:noinline
func plain() { inner() }

//go:noinline
func inner() {
	defer nothing()
	var m map[string]int
	m["x"] = 1
}

//go:noinline
func worker() {
	defer nothing()
	mid()
}

//go:noinline
func goroutine() {
	go worker()
	time.Sleep(time.Minute)
}

//go:noinline
func again() {
	defer func() {
		r := recover()
		panic(r)
	}()
	two()
}

//go:noinline
func repanic() {
	defer nothing()
	again()
}

// A deferred call raises the panic, for the first time or again, and it goes on past further deferring functions.
//
//go:noinline
func late() {
	defer func() { panic("late") }()
}

//go:noinline
func lateCaller() { late() }

//go:noinline
func passedOn() {
	defer nothing()
	lateCaller()
}

type span struct{}

//go:noinline
func (s *span) end() {
	if r := recover(); r != nil {
		defer panic(r)
	}
}

//go:noinline
func ended(s *span) {
	defer s.end()
	panic("ended")
}

//go:noinline
func endedCaller() {
	defer nothing()
	ended(&span{})
}

// A deferred call raises the panic and no function further out has a deferred call: the report still
// lists the function that deferred it and its callers.
//
//go:noinline
func alone() {
	defer func() { panic("alone") }()
}

//go:noinline
func aloneCaller() { alone() }

//go:noinline
func boom() { panic("boom") }

//go:noinline
func declared() { defer boom() }

//go:noinline
func declaredCaller() { declared() }

//go:noinline
func wrapped() { defer panic("wrapped") }

//go:noinline
func wrappedCaller() { wrapped() }

//go:noinline
func deferring() {
	defer nothing()
	panic("deferring")
}

//go:noinline
func deferringDeferred() { defer deferring() }

//go:noinline
func deferringCaller() { deferringDeferred() }

var cases = []struct {
	name string
	run  func()
}{
	{"two", func() { two() }},
	{"recursion", func() { recursion() }},
	{"apart", func() { outer() }},
	{"goroutine", func() { goroutine() }},
	{"repanic", func() { repanic() }},
	{"late", func() { passedOn() }},
	{"ended", func() { endedCaller() }},
	{"alone", func() { aloneCaller() }},
	{"declared", func() { declaredCaller() }},
	{"wrapped", func() { wrappedCaller() }},
	{"deferring", func() { deferringCaller() }},
}

func main() {
	if name := os.Getenv("CRASH_DEFERRING_CHILD"); name != "" {
		for _, c := range cases {
			if c.name == name {
				c.run()
			}
		}
		return
	}
	for _, c := range cases {
		parent(c.name)
	}
}

var function = regexp.MustCompile(`^(main\.(?:\(\*[A-Za-z]+\)\.)?[A-Za-z]+)((?:\.func|\.deferwrap)[0-9.]+)?\(`)

func parent(name string) {
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "CRASH_DEFERRING_CHILD="+name, "GOTRACEBACK=single")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()

	code := -1
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	}
	fmt.Println(name, "exit code:", code)

	scanner := bufio.NewScanner(&stderr)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "panic: ") {
			fmt.Println(" ", line)
		} else if match := function.FindStringSubmatch(line); match != nil {
			// The case closures and main itself are the harness's own.
			if match[1] != "main.main" && !strings.HasPrefix(line, "main.init") {
				fmt.Println("   ", match[1]+match[2])
			}
		}
	}
}
