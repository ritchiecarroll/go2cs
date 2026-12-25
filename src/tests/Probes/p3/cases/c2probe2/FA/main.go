package main

import "fmt"

type Getter interface{ Get() int }
type Runner interface{ Run() }

type Box[T any] struct{ v T }

func (b Box[T]) Get() int { return 1 }

type PBox[T any] struct{ v T }

func (b *PBox[T]) Get() int { return 2 }

type Op func(int) int

func (o Op) Get() int { return o(2) }

type Thunk func()

func (t Thunk) Run() { t() }

type Pair func() (int, error)

func (p Pair) Get() int { n, _ := p(); return n }

func main() {
	var g Getter = Box[func()]{v: func() {}}
	fmt.Println(g.Get())
	var g2 Getter = Box[func(int) int]{v: func(x int) int { return x }}
	fmt.Println(g2.Get())
	var g3 Getter = Op(func(x int) int { return x * 3 })
	fmt.Println(g3.Get())
	var g4 Getter = &PBox[func(string)]{}
	fmt.Println(g4.Get())
	var g5 Getter = Box[func() (int, error)]{}
	fmt.Println(g5.Get())
	var g6 Getter = Pair(func() (int, error) { return 7, nil })
	fmt.Println(g6.Get())
	var r Runner = Thunk(func() { fmt.Println("ran") })
	r.Run()
	f := func(x int) int { return x + 1 }
	var o Op = f
	fmt.Println(o(1))
	var h func(int) int = o
	fmt.Println(h(5))
	var t Thunk = func() { fmt.Println("thunk") }
	var plain func() = t
	plain()
	var g7 Getter = Box[[]func()]{}
	fmt.Println(g7.Get())
	var g8 Getter = Box[map[string]func(int) int]{}
	fmt.Println(g8.Get())
}
