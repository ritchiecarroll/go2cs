package main

import "fmt"

type HandlerFunc func(int) int

func (h HandlerFunc) Serve(v int) int { return h(v) }

type Server interface{ Serve(int) int }

func run[S Server](s S, v int) int { return s.Serve(v) }

func same[S Server](s S) S { return s }

func all[S Server](v int, ss ...S) (total int) {
	for _, s := range ss {
		total += s.Serve(v)
	}
	return
}

type table[S Server] struct{ s S }

func (t table[S]) call(v int) int { return t.s.Serve(v) }

func main() {
	h := HandlerFunc(func(v int) int { return v + 1 })
	fmt.Println(run(h, 1))
	fmt.Println(same(h)(2))
	fmt.Println(all(3, h, h))
	fmt.Println(table[HandlerFunc]{h}.call(4))
}
