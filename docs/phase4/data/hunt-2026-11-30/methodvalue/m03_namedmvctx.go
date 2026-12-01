package main

import "fmt"

type N int

func (n N) Get() N { return n }

type A [2]int

func (a A) First() int { return a[0] }

func call(f func() N) N { return f() }

func ret(n N) func() N {
	f := n.Get
	n = 100
	return f
}

func retDirect(n N) func() N {
	defer func() { n = 200 }()
	return n.Get
}

func main() {
	n := N(1)
	fs := []func() N{n.Get}
	n = 2
	m := map[string]func() N{"k": n.Get}
	n = 3
	fmt.Println(fs[0](), m["k"](), call(n.Get), ret(4)(), retDirect(5)())
	defer n.Get()
	go n.Get()
	a := A{1, 2}
	defer func(f func() int) { fmt.Println("deferred arr", f()) }(a.First)
	a[0] = 7
	b := a
	b[0] = 8
	fmt.Println(a[0], b[0])
	var x N = 10
	for i := 0; i < 2; i++ {
		f := x.Get
		x++
		fmt.Println("loop", f())
	}
}
