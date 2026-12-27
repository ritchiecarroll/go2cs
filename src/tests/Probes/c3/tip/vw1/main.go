package main

import (
	"fmt"

	"vw1/dep"
	"vw1/lib"
)

type visit func(int)

func (v visit) Visit(i int) { v(i) }

func all[E lib.Named](name string, mk func(int) E) {
	fmt.Println(name, "generic:", lib.Loop([]E{mk(1), mk(2)}, func(int) {}))
}

func main() {
	mk := func() []dep.T { return []dep.T{{N: 3}, {N: 2}, {N: 1}} }
	a := mk()
	fmt.Println("read:", lib.Read(a, func() { a[0].N = 9 }))
	b := mk()
	fmt.Println("loop:", lib.Loop(b, func(i int) { b[i].N *= 10 }))
	c := mk()
	lib.Sort(c)
	fmt.Println("sort:", c)
	d := mk()
	fmt.Println("set:", lib.Set(d, dep.T{N: 7}), d)
	e := mk()
	k := lib.Keep(e)
	e[0].N = 8
	fmt.Println("keep:", k())
	g := mk()
	start := make(chan bool)
	r := lib.Go(g, start)
	g[2].N = 6
	close(start)
	fmt.Println("go:", <-r)
	h := mk()
	fmt.Println("walk:", lib.Walk(h, visit(func(i int) { h[len(h)-1].N = 5 })))
	s := mk()
	fmt.Println("spread:", lib.Spread(func() { s[1].N = 4 }, s...))
	n := []dep.D{1, 2}
	fmt.Println("number:", lib.Loop(n, func(i int) { n[1] = 30 }))
	all("T", func(i int) dep.T { return dep.T{N: i} })
}
