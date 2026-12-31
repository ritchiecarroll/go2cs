package main

import "fmt"

// The first operand of an && or ||: its calls run before its other operands are read, as in any statement.

type node struct {
	v  int
	ok bool
	s  []int
	p  *node
}

func raise() int           { count++; return count }
func (b *node) up() int    { b.v++; return b.v }
func (b *node) yes() bool  { b.v++; return true }
func (b *node) set() int   { b.s = []int{b.v, 9}; b.v++; return 1 }
func raiseTwo() (int, int) { count += 10; return count, 1 }
func eq(a, b int) bool     { count++; return a == b }
func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
func say(s string) bool { fmt.Print(" ", s); return true }

func ifs(b *node) string {
	r := ""
	if b.v == b.up() && b.ok {
		r += "a"
	}
	if b.v != b.up() || b.ok {
		r += "b"
	} else {
		r += "B"
	}
	if x := b.v; b.v == b.up() && x < b.v {
		r += "c"
	} else if b.v == b.up() && !b.ok {
		r += "d"
	} else if b.v+b.up() == 2*b.v && b.yes() {
		r += "e"
	}
	if (b.v == b.up() && b.ok) || b.v > 100 {
		r += "f"
	}
	if !(b.v == b.up() && b.ok) && b.v < 100 {
		r += "g"
	}
	if b.ok && b.v == b.up() && b.v == b.up() || b.v == b.up() {
		r += "h"
	}
	return r
}

func loops(b *node) string {
	r := ""
	for b.v == b.up() && b.v < 20 {
		r += "l"
		if b.v%7 == 0 {
			b.v += 2
			continue
		}
	}
	for i := 0; b.v+i == b.up()+i && i < 3; i++ {
		r += "m"
	}
	for b.v*2 < b.up()+20 || b.v < 0 {
		r += "n"
	}
	return r
}

func rets(b *node) bool         { return b.v == b.up() && b.ok }
func rets2(b *node) (bool, int) { return b.v == b.up() && b.ok, b.v }
func anyRet(b *node) any        { return b.v == b.up() && b.ok }
func nots(b *node) bool         { return !(b.v == b.up() || !b.ok) }

type flag bool

func named(b *node) flag { return flag(b.v == b.up()) && flag(b.ok) }

func stores(b *node) string {
	x := b.v == b.up() && b.ok
	var y = b.v == b.up() && b.ok
	b.ok = b.v == b.up() && b.ok
	b.p.ok = b.v == b.up() || b.ok
	m := map[int]bool{}
	m[b.v] = b.v == b.up() && b.v > 1
	x = b.v == b.up() && x
	x, z := b.v == b.up() && x, b.up()
	return fmt.Sprint(x, y, b.ok, b.p.ok, m, z)
}

func inside(b *node) string {
	r := fmt.Sprint(b2i(b.v == b.up() && b.ok), b.v)
	r += fmt.Sprint(b.v, b2i(b.v == b.up() && b.ok)+b.v)
	r += fmt.Sprint([]bool{b.v == b.up() && b.ok, b.v == b.up() || b.ok})
	r += fmt.Sprint(map[string]bool{"k": b.v == b.up() && b.ok}["k"])
	f := func() bool { return b.v == b.up() && b.ok }
	r += fmt.Sprint(f())
	return r
}

func spreads(b *node) string {
	r := ""
	if eq(raiseTwo()) && b.v == b.up() {
		r += "a"
	}
	if count == raise() && eq(raiseTwo()) {
		r += "b"
	}
	if count+raise() > 0 && !eq(raiseTwo()) && count == raise() {
		r += "c"
	}
	if b2i(eq(raiseTwo()))+count == raise() && b.ok {
		r += "d"
	}
	if count == b2i(eq(raiseTwo())) && b.ok || count > 0 {
		r += "e"
	}
	return r + fmt.Sprint(count)
}

func sw(b *node) string {
	r := ""
	switch {
	case b.v == b.up() && !b.ok:
		r += "1"
	case b.v == b.up() || b.ok:
		r += "2"
	}
	switch b.v == b.up() && b.ok {
	case true:
		r += "3"
	case b.v == b.up() && b.ok:
		r += "4"
	}
	switch b.s[0] == b.set() || b.s[0] == b.set() {
	case true:
		r += "5"
	case false:
		r += "6"
	}
	return r + fmt.Sprint(b.v)
}

func chans(b *node) string {
	c := make(chan int, 4)
	c <- 1
	c <- 2
	c <- 3
	c <- 4
	r := ""
	n := 0
	add := func() int { n++; return n }
	if n == <-c && n == 0 {
		r += "a"
	}
	if n == add() && <-c == 2 {
		r += "b"
	}
	for n < add() && <-c > 0 && len(c) > 0 {
		r += "c"
	}
	return r + fmt.Sprint(n, len(c))
}

func elements(b *node) string {
	b.s = []int{5, 6}
	r := ""
	if b.s[0] == 0 && b.set() > 0 || b.s[b.set()] == 9 && b.s[0] > 0 {
		r += "a"
	}
	if len(b.s) > b.set() && cap(b.s) == b.set() || b.v > 3 {
		r += "b"
	}
	if counts[0] == func() int { counts = []int{7}; return 7 }() && len(counts) == 1 {
		r += "c"
	}
	return r + fmt.Sprint(b.v, b.s)
}

func firstDiv(a, b int) (r string) {
	defer func() { r += fmt.Sprint(" ", recover()) }()
	if a/b > b2i(say("div")) && say("no") {
		return "x"
	}
	return "y"
}

func labelled(b *node) string {
	r := ""
outer:
	for b.v == b.up() && b.v < 40 {
		for i := 0; ; i++ {
			if b.v+i == b.up()+i && i > 1 {
				r += "o"
				continue outer
			}
			if b.v > 30 {
				break outer
			}
		}
	}
	return r + fmt.Sprint(b.v)
}

type table struct {
	rows [][]int
	cols map[int][]int
	line [4]int
	text string
	grid [3][4]int
	next *table
}

func at(i int) int { fmt.Print("at", i, " "); return i }

func (t *table) wide(i int) bool {
	if len(t.rows[at(i)]) > 4 && at(9) > 0 {
		return true
	}
	return false
}
func wideOf(t *table) bool { return t.wide(0) }

// A nil pointer panics after the calls of its operand.
func firstNil(t *table) {
	try("slice", func() {
		if len(t.rows[at(0)]) > 4 && at(9) > 0 {
			fmt.Print(" long")
		}
	})
	try("map", func() {
		if len(t.cols[at(0)]) > 4 || at(9) > 0 {
			fmt.Print(" long")
		}
	})
	try("array", func() { fmt.Print(" ", t.line[at(0)] > 4 && at(9) > 0) })
	try("string", func() {
		for t.text[at(0)] > 4 && at(9) < 0 {
		}
	})
	try("grid", func() { fmt.Print(" ", t.grid[at(0)][at(1)] >= 0 && at(9) > 0) })
	try("next", func() { fmt.Print(" ", len(t.next.rows[at(0)]) > 4 && at(9) > 0) })
	try("case", func() {
		switch {
		case len(t.rows[at(0)]) > 4 && at(9) > 0:
			fmt.Print(" long")
		}
	})
	try("method", func() { fmt.Print(" ", wideOf(t)) })
}
func firstOperands() {
	fmt.Println(firstVar, firstOr, firstInCall, count)
	for _, ok := range []bool{false, true} {
		b := &node{ok: ok, s: []int{1}, p: &node{}}
		fmt.Println(ifs(b), b.v)
		fmt.Println(loops(b), b.v)
		fmt.Println(rets(b), anyRet(b), nots(b), named(b), b.v)
		fmt.Println(rets2(b))
		fmt.Println(stores(b), b.v)
		b.ok = ok
		fmt.Println(inside(b), b.v)
		fmt.Println(spreads(b), b.v)
		fmt.Println(sw(b))
		fmt.Println(chans(b))
		fmt.Println(elements(b))
		b.v = 0
		fmt.Println(labelled(b))
	}
	fmt.Println(firstDiv(1, 0), firstDiv(6, 2))

	firstNil(nil)
	firstNil(&table{rows: [][]int{{1, 2, 3, 4, 5}}, line: [4]int{5}, text: "a", next: &table{}})
	firstNil(&table{})
}
