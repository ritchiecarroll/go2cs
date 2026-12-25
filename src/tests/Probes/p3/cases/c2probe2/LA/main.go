package main

import "fmt"

type Runner interface{ Run() }

// Named func types whose names are the framework's delegate names.
type Action func()

func (a Action) Run() { a() }

type Func func(int) int

func (f Func) Run() { fmt.Println(f(3)) }

type Delegate func(string)

func (d Delegate) Run() { d("delegate") }

func each(fs []func()) {
	for _, f := range fs {
		f()
	}
}

func apply(f func(int) int, x int) int { return f(x) }

func main() {
	var r Runner = Action(func() { fmt.Println("action") })
	r.Run()
	r = Func(func(x int) int { return x * 2 })
	r.Run()
	r = Delegate(func(s string) { fmt.Println(s) })
	r.Run()
	each([]func(){func() { fmt.Println("plain") }})
	fmt.Println(apply(func(x int) int { return x + 1 }, 4))
	var a Action = func() { fmt.Println("a2") }
	var plain func() = a
	plain()
	defer func() { fmt.Println("deferred") }()
}
