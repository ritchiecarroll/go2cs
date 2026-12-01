package main

import "fmt"

type NF func() int

func (f NF) Peek() int { return f() }

type T struct{ n int }

func (t T) Get() int { return t.n }

func one() int { return 1 }

func x1() {
	t := T{1}
	tg := t.Get
	fmt.Printf("%T\n", tg)
}

func x2() {
	loc := NF(one)
	t := T{1}
	tg := t.Get
	fmt.Printf("%T %T\n", loc, tg)
}

func x3() {
	loc := NF(one)
	lp := loc.Peek
	fmt.Printf("%T\n", lp)
}

func main() { x1(); x2(); x3() }
