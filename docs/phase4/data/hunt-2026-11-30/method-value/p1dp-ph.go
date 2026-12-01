package main

import "fmt"

type NF func() int

func (f NF) Peek() int { return f() }

type T struct{ n int }

func (t T) Get() int { return t.n }

func use(g func() int) int { return g() }

func kind(x any) string {
	switch x.(type) {
	case NF:
		return "NF"
	case func() int:
		return "func() int"
	}
	return "other"
}

func main() {
	t := T{1}
	tg := t.Get
	var f func() int = tg
	fs := []func() int{tg}
	nf := NF(tg)
	fmt.Println(use(tg), f(), fs[0](), nf.Peek(), kind(tg), kind(nf))
	fmt.Printf("%T\n", tg)
}
