package main

import "fmt"

type Lookup[K comparable, V any] interface{ Get(k K) (V, bool) }

type table map[string]int

func (t table) Get(k string) (int, bool) { v, ok := t[k]; return v, ok }

type Gen[V any] Lookup[string, V]

func local() int {
	type L Lookup[string, int]
	var l L = table{"a": 1}
	v, _ := l.Get("a")
	return v
}

func open[T any](x Lookup[string, T]) T {
	type L Lookup[string, T]
	var l L = x
	v, _ := l.Get("a")
	return v
}

func main() {
	var g Gen[int] = table{"a": 2}
	v, _ := g.Get("a")
	fmt.Println(v, local(), open[int](table{"a": 3}), useG2())
}

type G2[V any] fmt.Stringer

type named struct{}

func (named) String() string { return "n" }

func useG2() string { var s G2[int] = named{}; return s.String() }
