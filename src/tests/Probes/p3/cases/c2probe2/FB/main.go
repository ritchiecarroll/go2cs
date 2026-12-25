package main

import "fmt"

type Getter interface{ Get() int }
type Runner interface{ Run() }

type Box[T any] struct{ v T }

func (b Box[T]) Get() int { return 1 }

// A local named func type whose name is the framework delegate's, beside a record over a plain func().
type Action func()

func (a Action) Run() { a() }

func main() {
	var g Getter = Box[func()]{v: func() {}}
	fmt.Println(g.Get())
	var g2 Getter = Box[Action]{v: func() {}}
	fmt.Println(g2.Get())
	var r Runner = Action(func() { fmt.Println("action") })
	r.Run()
}
