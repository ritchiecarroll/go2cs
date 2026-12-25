package main

import "fmt"

type Getter interface{ Get() int }

type Box[T any] struct{ v T }

func (b Box[T]) Get() int { return 1 }

type Action struct{ n int }

func (a Action) Get() int { return a.n }

func run(f func()) { f() }

func main() {
	var g Getter = Box[func()]{}
	var a Getter = Action{n: 2}
	var b Getter = Box[Action]{}
	run(func() {})
	fmt.Println(g.Get(), a.Get(), b.Get())
}
