package main

import "fmt"

// The right side writes what a target reads: an index, a key, a pointer or a slice at package level, or a local
// variable a func literal writes. Go runs the targets' calls, then the right side, and reads the rest after them.

type cell struct {
	n    int
	f    F
	err  error
	next *cell
}

var (
	row   int
	name  string
	here  *cell
	cells []int
	trace []string
)

func mark(s string, i int) int { trace = append(trace, s); return i }
func of(p *cell) *cell         { trace = append(trace, fmt.Sprint("of", p.n)); return p }
func start() {
	row, name, trace = 0, "a", nil
	here = &cell{n: 1, next: &cell{n: 2}}
	cells = make([]int, 3)
}
func moves(n int) (int, int) {
	trace = append(trace, "moves")
	row, name, here, cells = row+1, name+"b", here.next, make([]int, 4)
	return n, n + 1
}
func movesFunc(n int) (func() int, *stringer, int) {
	a, _ := moves(n)
	return func() int { return a }, &stringer{a}, a
}

func targetCalls() {
	start()
	old, first := cells, here
	cells[row], cells[2] = moves(1)
	fmt.Println(old, cells, row)

	here = first
	here.n, here.next = func() (int, *cell) { here = first.next; return 7, nil }()
	fmt.Println(first.n, first.next != nil, here.n, here.next == nil)

	start()
	first = here
	var fs [4]F
	strs := map[string]fmt.Stringer{}
	fs[row], strs[name], here.n = movesFunc(10)
	fmt.Println(vals(fs[:]), len(strs), strs["ab"], first.n, here.n)

	start()
	first = here
	fs = [4]F{}
	of(here).f, strs[fmt.Sprint(name, mark("k", 3))], fs[row] = func() (func() int, *stringer, func() int) {
		f, s, _ := movesFunc(20)
		return f, s, f
	}()
	fmt.Println(val(first.f), here.f == nil, strs["a3"], vals(fs[:]), trace)

	start()
	var g F
	var s fmt.Stringer
	g, s, cells[row] = movesFunc(30)
	fmt.Println(val(g), s, cells)

	start()
	var n int
	n, cells[mark("at", row)] = moves(40)
	fmt.Println(n, cells, trace)

	start()
	i := 0
	next := func() (int, bool) { i++; return i * 10, true }
	a, oks := make([]int, 3), make([]bool, 3)
	a[i], oks[i] = next()
	for a[i], oks[2] = next(); i < 2; a[i], oks[0] = next() {
	}
	fmt.Println(a, oks, i)

	c := make(chan int, 1)
	c <- 5
	a[<-c-4], c = func() (int, chan int) { trace = append(trace, "fn"); return 6, nil }()
	fmt.Println(a, c == nil, trace)

	start()
	func() {
		defer func() { fmt.Println(recover() != nil, trace) }()
		fs[mark("far", 9)], row = fn(1)
	}()
	func() {
		defer func() { fmt.Println(recover() != nil, trace) }()
		here = nil
		cells = make([]int, 4)
		of(&cell{}).next.err, row = nil, 1
	}()
	func() {
		defer func() { fmt.Println(recover() != nil, row, len(cells)) }()
		cells[row+3], row = moves(50)
	}()
}
