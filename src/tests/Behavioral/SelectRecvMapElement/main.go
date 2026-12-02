package main

import (
	"fmt"
	"sort"
)

// A select receive case may assign the received value to any addressable target or map index
// expression; the target is evaluated only when its case is chosen.

type box struct{ n int }

func key(s string) string {
	fmt.Println("key evaluated:", s)
	return s
}

// A map of arrays stores through the map's setter; a type parameter constrained to a map indexes as the map does.
func recvInto[K comparable, V any, MM ~map[K]V](m MM, k K, c chan V) {
	select {
	case m[k] = <-c:
	}
}

func main() {
	m := map[string]int{}
	ch := make(chan int, 1)
	ch <- 5
	select {
	case m["k"] = <-ch:
		fmt.Println("map element:", m["k"])
	}

	var ok bool
	ch <- 6
	select {
	case m["v"], ok = <-ch:
		fmt.Println("map element, ok:", m["v"], ok)
	}

	close(ch)
	select {
	case m["closed"], ok = <-ch:
		fmt.Println("closed channel:", m["closed"], ok, len(m))
	}

	// The target's operands are evaluated only for the chosen case.
	ready := make(chan int, 1)
	idle := make(chan int)
	ready <- 7
	select {
	case m[key("chosen")] = <-ready:
	case m[key("not chosen")] = <-idle:
	}
	fmt.Println("chosen:", m["chosen"])

	// Other targets beside the map element.
	strs := map[int]string{}
	sc := make(chan string, 1)
	sc <- "s"
	select {
	case strs[1] = <-sc:
	}
	b := box{}
	arr := []int{0, 0}
	p := new(int)
	nc := make(chan int, 3)
	nc <- 1
	nc <- 2
	nc <- 3
	for i := 0; i < 3; i++ {
		select {
		case b.n = <-nc:
		case arr[1] = <-idle:
		case *p = <-idle:
		}
	}
	fmt.Println("other targets:", strs[1], b.n, arr, *p)

	arrs := map[int][2]int{}
	ac := make(chan [2]int, 1)
	ac <- [2]int{8, 9}
	select {
	case arrs[1] = <-ac:
	}
	fmt.Println("map of arrays:", arrs[1], len(arrs))

	gm := map[string]int{}
	gc := make(chan int, 1)
	gc <- 10
	recvInto(gm, "g", gc)
	fmt.Println("type parameter map:", gm["g"])

	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Println("keys:", keys)
}
