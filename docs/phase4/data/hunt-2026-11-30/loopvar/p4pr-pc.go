package main

import "fmt"

type counter struct{ n int }

func (c *counter) inc() { c.n++ }

type mid struct{ e counter }

type top struct{ *mid }

func ranged() {
	tops := []top{{&mid{}}, {&mid{}}}
	var fs []func()
	func() {
		for _, r := range tops {
			defer r.e.inc()
			fs = append(fs, func() { r.e.inc() })
			fs = append(fs, r.e.inc)
		}
	}()
	for _, f := range fs {
		f()
	}
	fmt.Println("ranged", tops[0].e.n, tops[1].e.n)
}

func clause() {
	a, b := &mid{}, &mid{}
	var fs []func()
	func() {
		for r, i := (top{a}), 0; i < 2; r, i = (top{b}), i+1 {
			defer r.e.inc()
			fs = append(fs, func() { r.e.inc() })
		}
	}()
	for _, f := range fs {
		f()
	}
	fmt.Println("clause", a.e.n, b.e.n)
}

func rebound() {
	a, b := &mid{}, &mid{}
	r := top{a}
	f := func() { r.e.inc() }
	g := r.e.inc
	defer func() { fmt.Println("rebound", a.e.n, b.e.n) }()
	defer r.e.inc()
	r = top{b}
	f()
	g()
}

func main() {
	ranged()
	clause()
	rebound()
}
