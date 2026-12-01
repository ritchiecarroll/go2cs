package main

import (
	"fmt"
	"iter"
	"maps"
	"slices"
)

func count(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 0; i < n; i++ {
			if !yield(i) {
				fmt.Println("  stop at", i)
				return
			}
		}
		fmt.Println("  exhausted")
	}
}

func pairs() iter.Seq2[string, int] {
	return func(yield func(string, int) bool) {
		_ = yield("a", 1) && yield("b", 2) && yield("c", 3)
	}
}

func find(n int) int {
	for v := range count(10) {
		if v == n {
			return v * 100
		}
	}
	return -1
}

func deferInBody() (out []string) {
	for v := range count(3) {
		defer func() { out = append(out, fmt.Sprint("d", v)) }()
	}
	out = append(out, "body-done")
	return
}

func panicInBody() (res string) {
	defer func() { res = fmt.Sprint("recovered ", recover()) }()
	for v := range count(5) {
		if v == 2 {
			panic("in body")
		}
	}
	return "no"
}

func main() {
	for v := range count(3) {
		fmt.Println("v", v)
	}
	for v := range count(5) {
		if v == 2 {
			break
		}
		fmt.Println("w", v)
	}
	for k, v := range pairs() {
		if k == "b" {
			continue
		}
		fmt.Println(k, v)
	}
	fmt.Println(find(4), find(20))
	fmt.Println(deferInBody())
	fmt.Println(panicInBody())
	// nested with labeled continue/break
outer:
	for i := range count(3) {
		for j := range count(3) {
			if j == 1 {
				continue outer
			}
			if i == 2 {
				break outer
			}
			fmt.Println("ij", i, j)
		}
	}
	// stdlib iterators
	m := map[string]int{"z": 1, "y": 2, "x": 3}
	for _, k := range slices.Sorted(maps.Keys(m)) {
		fmt.Print(k, " ")
	}
	fmt.Println()
	for i, s := range slices.Backward([]string{"p", "q", "r"}) {
		fmt.Print(i, s, " ")
	}
	fmt.Println()
	// closures capture per-iteration range-func vars
	var fs []func() int
	for v := range count(3) {
		fs = append(fs, func() int { return v })
	}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	fmt.Println()
	// goto out of a range-func body is not allowed; use return from closure inside
	res := func() string {
		for v := range count(4) {
			if v == 1 {
				return "early"
			}
		}
		return "late"
	}()
	fmt.Println(res)
}
