package main

import (
	"fmt"
	"runtime"
)

// The runtime names a method as Go spells it, whatever C# calls it.

func caller() string {
	pc, _, _, _ := runtime.Caller(1)
	return runtime.FuncForPC(pc).Name()
}

type named func() string

func (n named) Invoke() string   { return caller() + " " + n() }
func (n named) ToString() string { return caller() }
func (n *named) Combine() string { return caller() }
func (n named) Target() (s string) {
	defer func() { recover(); s = caller() }()
	panic(1)
}

type caught struct{}

func (caught) GetHashCode() string { return caller() }

// Main is not the program's entry point.
func Main() string { return caller() }

type invoker interface{ Invoke() string }

func names() {
	n := named(caller)
	fmt.Println(n.Invoke(), n.ToString(), n.Combine(), n.Target(), caught{}.GetHashCode(), Main())
	fmt.Println(invoker(n).Invoke())
}
