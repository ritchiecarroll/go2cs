package main

import (
	"fmt"
	"runtime"
)

// The panic comes out of the frame that called Goexit, and a frame further out recovers it.
func inner() {
	defer func() { panic("x") }()
	runtime.Goexit()
}

func outer() {
	defer func() { fmt.Println("recovered", recover()) }()
	inner()
	fmt.Println("not reached")
}

// The same frame recovers it.
func same() {
	defer func() { fmt.Println("recovered", recover()) }()
	defer func() { panic("y") }()
	runtime.Goexit()
}

// The deferred function recovers its own panic.
func own() {
	defer func() {
		defer func() { fmt.Println("recovered", recover()) }()
		panic("z")
	}()
	runtime.Goexit()
}

// Goexit in a deferred call while a panic runs; the panic is recovered further out.
func inDefer() {
	defer func() { fmt.Println("recovered", recover()) }()
	defer func() { runtime.Goexit() }()
	panic("w")
}

// Goexit in a deferred call after a normal return.
func after() int {
	defer func() { runtime.Goexit() }()
	return 1
}

func run(n string, f func()) {
	done := make(chan bool)
	go func() {
		ended := "exited"
		defer func() { fmt.Println(n, ended, recover()); done <- true }()
		f()
		ended = "returned"
	}()
	<-done
}

func main() {
	run("outer", outer)
	run("same", same)
	run("own", own)
	run("inDefer", inDefer)
	run("after", func() { fmt.Println(after()) })
	run("twice", func() { defer func() { recover() }(); outer() })
}
