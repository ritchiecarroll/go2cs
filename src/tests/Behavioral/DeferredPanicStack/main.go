// A stack read in a recover lists every function between the panic and the handler, also where a deferred call raised
// the panic: again (`defer panic(r)`), or for the first time.
package main

import (
	"errors"
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
)

func show(label string) {
	var names []string
	lines := strings.Split(string(debug.Stack()), "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "main.") {
			at := lines[i+1][strings.LastIndex(lines[i+1], ":")+1:]
			at, _, _ = strings.Cut(at, " ")
			names = append(names, line[:strings.LastIndex(line, "(")]+":"+at)
		}
		if strings.HasPrefix(line, "panic(") {
			names = append(names, "panic")
		}
	}
	fmt.Println(label, "stack  :", strings.Join(names, " "))

	pc := make([]uintptr, 64)
	frames := runtime.CallersFrames(pc[:runtime.Callers(1, pc)])
	names = nil
	for {
		f, more := frames.Next()
		if strings.HasPrefix(f.Function, "main.") || f.Function == "runtime.gopanic" {
			names = append(names, fmt.Sprintf("%s:%d", f.Function, f.Line))
		}
		if !more {
			break
		}
	}
	fmt.Println(label, "callers:", strings.Join(names, " "))
}

func handle(label string) {
	if r := recover(); r != nil {
		show(label)
	}
}

type span struct{ n int }

//go:noinline
func (s *span) End() {
	if r := recover(); r != nil {
		defer panic(r)
		s.n++
	}
}

// the handler is in the function that deferred End
//
//go:noinline
func otelShape(s *span) {
	defer handle("otel")
	defer s.End()
	panic(errors.New("boom"))
}

// the handler is further out
//
//go:noinline
func inner(s *span) {
	defer s.End()
	panic(errors.New("boom"))
}

//go:noinline
func outer(s *span) {
	defer handle("outer")
	inner(s)
}

//go:noinline
func low() { panic("low") }

//go:noinline
func viaLiteral() { defer func() { low() }() }

//go:noinline
func literalOuter() {
	defer handle("literal")
	viaLiteral()
}

//go:noinline
func named() { defer func() { recover() }(); panic("quiet") }

//go:noinline
func raiser() { panic("raiser") }

//go:noinline
func viaNamed() { defer raiser() }

//go:noinline
func namedOuter() {
	defer handle("named")
	viaNamed()
}

//go:noinline
func repanic() {
	defer func() { panic(recover()) }()
	panic("again")
}

//go:noinline
func repanicOuter() {
	defer handle("repanic")
	repanic()
}

//go:noinline
func three() { inner(&span{}) }

//go:noinline
func middle() { defer func() {}(); three() }

//go:noinline
func deepOuter() {
	defer handle("deep")
	middle()
}

//go:noinline
func deferred(n int) { panic(n) }

//go:noinline
func viaDeferred() { defer deferred(1) }

//go:noinline
func deferredOuter() {
	defer handle("argument")
	viaDeferred()
}

// Go numbers a function's wrapped go and defer statements together, in source order; a call of a function value or
// of a function with neither parameters nor results is not wrapped, and a literal has a count of its own.
func nothing() {}

func (s *span) note() {}

func send(done chan<- int, v int) { done <- v }

const debugging = false

// Go compiles the call of a generic function's instance into a wrapper too, and drops what a constant condition rules
// out before it numbers the wrappers.
func generic[T any]() {}

//go:noinline
func numbered(s *span) {
	defer handle("numbered")
	defer func() {}()
	defer nothing()
	defer fmt.Print()
	defer s.note()
	done := make(chan int)
	go send(done, 1)
	<-done
	func() { defer fmt.Print() }()
	for range 1 {
		defer s.note()
	}
	defer generic[int]()
	if debugging {
		defer s.note()
	}
	for false {
		defer s.note()
	}
	switch {
	case false:
		defer s.note()
	}
	defer panic("numbered")
}

func main() {
	otelShape(&span{})
	outer(&span{})
	literalOuter()
	named()
	namedOuter()
	repanicOuter()
	deepOuter()
	deferredOuter()
	numbered(&span{})
}
