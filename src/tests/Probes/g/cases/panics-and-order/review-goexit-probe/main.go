package main

import (
	"fmt"
	"runtime"
)

func run(name string, f func()) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer fmt.Println(name, "goroutine-level defer ran")
		f()
		fmt.Println(name, "f RETURNED normally")
	}()
	<-done
}

// c: a recovered panic raised during a deferred Goexit: does the frame return, or does the Goexit resume?
func caseC() {
	defer fmt.Println("C after-recover defer ran")
	defer func() { fmt.Println("C recover:", recover()) }()
	defer func() { panic("B") }()
	defer runtime.Goexit()
}

// d: a deferred Goexit inside a CALLEE's frame; the caller's defers and its code after the call
func caseDInner() {
	defer fmt.Println("D inner remaining defer ran")
	defer runtime.Goexit()
}
func caseD() {
	defer fmt.Println("D outer defer ran, recover:", "n/a")
	caseDInner()
	fmt.Println("D outer continued after callee (WRONG if printed)")
}

// e: deferred Goexit while panicking; a later recover reads nil; the outer frame's recover?
func caseEInner() {
	defer func() { fmt.Println("E inner recover:", recover()) }()
	defer runtime.Goexit()
	panic("A")
}
func caseE() {
	defer func() { fmt.Println("E outer recover:", recover()) }()
	caseEInner()
}

// f: a recover()ed panic in a defer that ran because of a deferred Goexit, in the CALLER frame
func caseFInner() {
	defer runtime.Goexit()
}
func caseF() {
	defer func() { fmt.Println("F outer recover:", recover()) }()
	defer func() { panic("B2") }()
	caseFInner()
}

func main() {
	run("C", caseC)
	run("D", caseD)
	run("E", caseE)
	run("F", caseF)
	fmt.Println("main done")
}
