// A type over another package's array compared with the unnamed array: comparisons only, no conversion between them.
package main

import (
	"fmt"

	"fc3/dep"
)

type local dep.Grid

type chain dep.Board

type own [2]int

type ownChain own

type myKey dep.Key

type holder struct {
	L local
	C chain
	U [2]int
	G dep.Grid
}

func main() {
	l, u, v := local{1, 2}, [2]int{1, 2}, [2]int{1, 3}
	fmt.Println(1, l == u, u == l, l != u, u != l, l == v, v == l, l != v, v != l)
	c, b, g := chain{1, 2}, dep.Board{1, 2}, dep.Grid{1, 2}
	fmt.Println(2, c == u, u == c, c != u, c == v, v != c, b == u, u == b, b != v, g == u, u == g, g != v, v == g, dep.Same(g, u), dep.SameBoard(b, v))
	r := ""
	switch l {
	case [2]int{2, 1}:
		r += "a"
	case u:
		r += "b"
	default:
		r += "c"
	}
	switch u {
	case l:
		r += "d"
	default:
		r += "e"
	}
	switch c {
	case v, [2]int{1, 2}:
		r += "f"
	default:
		r += "g"
	}
	switch v {
	case c, g, b:
		r += "h"
	default:
		r += "i"
	}
	for _, x := range []any{l, u, c, g, b, own{1, 2}, &l, myKey{}} {
		switch y := x.(type) {
		case [2]int:
			r += fmt.Sprint(" u", y == l, y == c)
		case local:
			r += fmt.Sprint(" l", y == u, v == y)
		case chain:
			r += fmt.Sprint(" c", y == u, v != y)
		case dep.Grid:
			r += fmt.Sprint(" g", y == u)
		case dep.Board:
			r += fmt.Sprint(" b", u == y)
		case own:
			r += fmt.Sprint(" o", u == y)
		case *local:
			r += fmt.Sprint(" p", *y == u, v == *y)
		default:
			r += " -"
		}
	}
	fmt.Println(3, r)
	pl, pu, pc := &l, &u, &c
	fmt.Println(4, *pl == u, u == *pl, l == *pu, *pu != l, *pl == *pu, *pc == *pu, *pu == *pc, *pc != v)
	h := holder{L: local{1, 2}, C: chain{3, 4}, U: [2]int{1, 2}, G: dep.Grid{3, 4}}
	ph := &h
	fmt.Println(5, h.L == h.U, h.U == h.L, h.C == u, h.C != [2]int{3, 4}, ph.L == ph.U, ph.U != ph.L, h.G == h.U, [2]int{3, 4} == ph.G, h == holder{local{1, 2}, chain{3, 4}, [2]int{1, 2}, dep.Grid{3, 4}})
	fmt.Println(6, l == [2]int{1, 2}, [2]int{1, 2} == l, [...]int{1, 2} == l, l != [2]int{}, c == [2]int{1, 2}, [2]int{2, 1} == c)
	if l == ([2]int{1, 2}) && ([2]int{1, 2}) == l && c != ([2]int{}) {
		fmt.Println(7, "if")
	}
	o, oc := own{1, 2}, ownChain{1, 2}
	fmt.Println(8, o == u, u == o, oc == u, u != oc, o == [2]int{1, 3}, [2]int{1, 2} == oc)
	k := myKey{1, 2, 3, 4}
	kb := [4]byte{1, 2, 3, 4}
	fmt.Println(9, k == kb, kb == k, k != kb, k == [4]byte{1, 2, 3, 4}, [4]byte{9} == k, dep.Key{1, 2, 3, 4} == kb)
	ls := []local{{1, 2}, {3, 4}}
	us := [][2]int{{1, 2}, {3, 5}}
	n := 0
	for i := range ls {
		if ls[i] == us[i] {
			n++
		}
		if us[i] != ls[i] {
			n += 10
		}
	}
	m := map[string]local{"a": {1, 2}}
	fmt.Println(10, n, m["a"] == u, u == m["a"], m["b"] == [2]int{}, func() bool { return l == u }(), func(x local, y [2]int) bool { return y == x }(l, v))
}
