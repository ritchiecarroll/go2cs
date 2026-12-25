package main

import (
	"fmt"
	"runtime"
)

func inner() {
	defer func() { panic("x") }()
	runtime.Goexit()
}

func again() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recovered", r)
			runtime.Goexit()
		}
	}()
	inner()
}

func innerRecovers() {
	defer func() { fmt.Println("recovered", recover()) }()
	defer func() { panic("y") }()
	runtime.Goexit()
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
	run("again", again)
	run("innerRecovers", func() { innerRecovers(); fmt.Println("not reached") })
}
