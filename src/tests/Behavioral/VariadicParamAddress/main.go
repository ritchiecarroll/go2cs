package main

import (
	"fmt"
	"sync"
)

// A variadic parameter is a variable like any other: a store through its address changes what the function reads
// afterwards. Called with s..., it starts as the caller's slice, so a store to an element reaches the caller too.

func store(vals ...int) {
	p := &vals
	*p = append(*p, 9)
	fmt.Println("store", vals, len(vals), p == &vals)
}

type option struct {
	name  string
	level int
}

func withDefaults(opts *[]option) {
	if len(*opts) == 0 {
		*opts = append(*opts, option{"default", 1})
	}
	*opts = append(*opts, option{"last", 2})
}

func construct(name string, opts ...option) {
	withDefaults(&opts)
	fmt.Println("construct", name, opts)
}

func count(xs *[]int) int { return len(*xs) }

func onlyRead(vals ...int) { fmt.Println("only read", count(&vals), vals) }

type holder struct{ list *[]string }

func (h holder) add(s string) { *h.list = append(*h.list, s) }

func inStruct(names ...string) {
	h := holder{&names}
	h.add("x")
	names = append(names, "y")
	fmt.Println("in a struct", names, *h.list)
}

func returned(vals ...int) (*[]int, func() []int) {
	return &vals, func() []int { return vals }
}

func inClosure(vals ...int) {
	add := func(n int) { p := &vals; *p = append(*p, n) }
	add(7)
	fmt.Println("in a closure", vals)
	vals = vals[1:]
	add(8)
	fmt.Println("in a closure", vals)
}

func redefined(vals ...int) {
	add := func(n int) { p := &vals; *p = append(*p, n) }
	add(7)
	vals, size := vals[1:], len(vals)
	add(8)
	fmt.Println("redefined", vals, size)
}

func inGoroutine(vals ...int) {
	var wg sync.WaitGroup
	wg.Add(1)
	go func(p *[]int) {
		defer wg.Done()
		*p = append(*p, 1)
		vals = append(vals, 2)
	}(&vals)
	wg.Wait()
	fmt.Println("in a goroutine", vals)
}

func inDefer(vals ...int) {
	defer func() { fmt.Println("in a defer", vals) }()
	defer push(&vals, 5)
	p := &vals
	*p = append(*p, 4)
}

func push(p *[]int, n int) { *p = append(*p, n) }

type server struct{ opts []option }

func (s *server) configure(opts ...option) *server {
	withDefaults(&opts)
	s.opts = opts
	return s
}

func (s server) names(extra ...string) []string {
	p := &extra
	for _, o := range s.opts {
		*p = append(*p, o.name)
	}
	return extra
}

func grow[T any](v T, vals ...T) []T {
	p := &vals
	*p = append(*p, v)
	return vals
}

type stack[T any] struct{ all []T }

func (s *stack[T]) push(vals ...T) int {
	reverse(&vals)
	s.all = append(s.all, vals...)
	return len(vals)
}

func reverse[T any](p *[]T) {
	var out []T
	for i := len(*p) - 1; i >= 0; i-- {
		out = append(out, (*p)[i])
	}
	*p = out
}

var atPackageLevel = func(vals ...int) []int {
	p := &vals
	*p = append(*p, 3)
	return vals
}

func literals(vals ...int) {
	inner := func(vals ...int) {
		p := &vals
		*p = append(*p, 6)
		fmt.Println("literal", vals)
	}
	inner(vals...)
	inner()
	func(params ...string) {
		push := func(s string) { p := &params; *p = append(*p, s) }
		push("b")
		params, n := append(params, "c"), len(params)
		fmt.Println("called in place", params, n)
	}("a")
	size := func(vals ...int) int { p := &vals; *p = (*p)[:1]; return len(vals) }(4, 5, 6)
	fmt.Println("with a result", size, vals)
}

// Each of these is called with s... and with a list.
func elements(vals ...int) {
	vals[0] = 1
	p := &vals
	(*p)[1] = 2
	e := &vals[2]
	*e = 3
	*p = append(*p, 4)
	(*p)[0]++
	fmt.Println("elements", vals, cap(vals) >= 4)
}

func forward(vals ...int) {
	push(&vals, 10)
	elements(vals...)
	fmt.Println("forward", vals)
}

func kinds(vals ...any) {
	p := &vals
	*p = append(*p, len(*p), p == &vals)
	for i, v := range vals {
		fmt.Print(i, "=", v, " ")
	}
	fmt.Println()
}

func rows(string int, rows ...[2]int) {
	q := &rows
	(*q)[0][1] = string
	*q = append(*q, [2]int{string, string})
	fmt.Println("rows", rows)
}

type list []int

func (l *list) add(n int) { *l = append(*l, n) }

func converted(vals ...int) {
	l := (*list)(&vals)
	l.add(5)
	fmt.Println("converted", vals)
}

func main() {
	store(4)
	store()
	construct("empty")
	construct("one", option{"o", 5})
	onlyRead(1, 2, 3)
	inStruct("a", "b")
	p, read := returned(1)
	*p = append(*p, 2)
	fmt.Println("returned", read())
	inClosure(1, 2)
	redefined(1, 2)
	inGoroutine(0)
	inDefer(3)
	s := new(server).configure(option{"s", 0})
	fmt.Println("method", s.opts, s.names("first"))
	fmt.Println("generic", grow("z", "a", "b"), grow(1.5), grow[error](nil))
	var st stack[rune]
	fmt.Println("generic method", st.push('a', 'b', 'c'), string(st.all))
	fmt.Println("package level", atPackageLevel(1, 2))
	literals(1)
	shared := make([]int, 3, 5)
	elements(shared...)
	fmt.Println("caller", shared, shared[:4])
	elements(7, 7, 7)
	forward(shared[:3:3]...)
	fmt.Println("caller", shared)
	store(shared[:1]...)
	fmt.Println("caller", shared)
	kinds("a", 2, nil)
	grid := [][2]int{{1, 1}}
	rows(8, grid...)
	rows(9, grid[0])
	fmt.Println("caller", grid)
	converted(1)
	elementFields()
}
