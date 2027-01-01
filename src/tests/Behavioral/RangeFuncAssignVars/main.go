package main

import "fmt"

// A range over a function that assigns variables that exist, in each form the loop takes.
var last int
var lastKey, lastValue string

func seq(yield func(int) bool)             { _ = yield(6) && yield(7) }
func seq2(yield func(string, string) bool) { _ = yield("a", "b") && yield("c", "d") }

func plain() {
	for last = range seq {
	}
	for lastKey, lastValue = range seq2 {
	}
	fmt.Println(last, lastKey, lastValue)
}

func deferring() {
	last = 0
	for last = range seq {
		defer fmt.Println("deferred", last)
	}
	fmt.Println(last)
}

func deferring2() {
	lastKey, lastValue = "", ""
	for lastKey, lastValue = range seq2 {
		defer fmt.Println("deferred", lastKey)
	}
	for _, lastValue = range seq2 {
		defer fmt.Println("deferred", lastValue)
	}
	for lastKey = range seq2 {
		defer fmt.Println("deferred", lastKey)
	}
	fmt.Println(lastKey, lastValue)
}

func blocking() {
	last = 0
	ch := make(chan int, 4)
	for last = range seq {
		ch <- last
	}
	fmt.Println(last, len(ch))
}

type cell struct {
	n    int
	pair [2]int
}

func arrays(yield func(int, [2]int) bool) { _ = yield(1, [2]int{1, 2}) && yield(2, [2]int{3, 4}) }

func elements() {
	x := 0
	c := &cell{}
	view := c.pair[:]
	b := []byte("foo")
	m := map[string]int{}
	held := map[string][2]int{}
	list := []int{0, 0}
	for x = range seq {
		defer fmt.Println("deferred", x)
	}
	for c.n, c.pair = range arrays {
		defer fmt.Println("deferred", c.pair)
	}
	for list[1], held[string(b)] = range arrays {
		defer fmt.Println("deferred", held)
	}
	for m[string(b)] = range seq {
		defer fmt.Println("deferred", m)
	}
	b[0] = 'b'
	fmt.Println(x, *c, view, list, m, held)
}

func pointer(p *cell) {
	for p = range func(yield func(*cell) bool) { _ = yield(&cell{n: 8}) && yield(&cell{n: 9}) } {
		defer fmt.Println("deferred", p.n)
	}
	fmt.Println(p.n)
}

func main() {
	plain()
	deferring()
	deferring2()
	blocking()
	elements()
	pointer(&cell{n: 1})

	assignsBeforeTheCheck()
	valueCopies()
}
