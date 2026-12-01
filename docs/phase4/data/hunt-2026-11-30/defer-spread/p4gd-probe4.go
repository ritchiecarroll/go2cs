package main

import "fmt"

type Name string

func (n Name) String() string { return "name:" + string(n) }

type M map[string]int

type box struct{ m map[string]int }

func gen[K comparable, V any, MM ~map[K]V](m MM, k K, ch chan V) {
	select {
	case m[k] = <-ch:
	}
}

func key(s string) string { fmt.Println("key", s); return s }

func main() {
	ch := make(chan int, 4)
	c2 := make(chan int, 4)
	m := map[string]int{}
	oks := map[string]bool{}
	mm := map[string]map[string]int{"a": {}}
	var nm M = M{}
	pm := &m
	b := &box{m: map[string]int{}}
	anys := map[string]any{}
	strs := map[string]fmt.Stringer{}
	names := make(chan Name, 1)
	ms := map[string][]int{"s": {0, 0}}
	arrs := map[int][2]int{}
	ac := make(chan [2]int, 1)

	ch <- 1
	select {
	case m["a"], oks["a"] = <-ch:
	}
	ch <- 2
	select {
	case mm["a"]["b"] = <-ch:
	}
	ch <- 3
	select {
	case nm["n"] = <-ch:
	}
	ch <- 4
	select {
	case (*pm)["p"] = <-ch:
	}
	ch <- 5
	select {
	case b.m["f"] = <-ch:
	}
	ch <- 6
	select {
	case anys["i"] = <-ch:
	}
	names <- "x"
	select {
	case strs["s"] = <-names:
	}
	ch <- 7
	select {
	case ms["s"][1] = <-ch:
	}
	ac <- [2]int{8, 9}
	select {
	case arrs[0] = <-ac:
	}
	// two cases over one map, in a loop, with a default
	ch <- 10
	c2 <- 20
	for i := 0; i < 3; i++ {
		select {
		case m[key("one")] = <-ch:
		case m[key("two")] = <-c2:
		default:
			fmt.Println("default")
		}
	}
	gm := map[string]int{}
	ch <- 11
	gen(gm, "g", ch)
	fmt.Println(m["a"], oks["a"], mm["a"]["b"], nm["n"], m["p"], b.m["f"], anys["i"], strs["s"], ms["s"], arrs[0], len(m), gm["g"])
}
