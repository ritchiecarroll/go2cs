package main

import (
	"errors"
	"fmt"
	"sort"
	"sync"
)

type adder interface{ sum(xs ...int) int }
type impl struct{ last *[]int }

func (i *impl) sum(xs ...int) int {
	i.last = &xs
	t := 0
	for _, x := range xs {
		t += x
	}
	return t
}

type fn func(xs ...string) *[]string

func deep(xs ...int) (total int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v %v", r, xs)
		}
	}()
	f := func() func() {
		return func() { p := &xs; *p = append(*p, 1); xs, n := xs[1:], len(xs); total += n + len(xs) }
	}
	f()()
	xs = append(xs, 2)
	f()()
	panic("stop")
}

func loop(xs ...int) (ps []*[]int) {
	for i := range 3 {
		q := &xs
		*q = append(*q, i)
		ps = append(ps, q)
	}
	return
}

func ptrs(xs ...*int) { p := &xs; *p = append(*p, new(int)); *(*p)[0] = 5; fmt.Println(len(xs), *xs[0]) }

func nested(xs ...[]int) { p := &xs; (*p)[0][0] = 7; *p = append(*p, nil); fmt.Println(xs) }

func errs(es ...error) error { p := &es; *p = append(*p, errors.New("x")); return errors.Join(es...) }

func swap(a int, xs ...int) {
	p, q := &a, &xs
	*p, *q = len(*q), []int{*p}
	fmt.Println(a, xs)
}

func capturedOnly(xs ...int) {
	see := func() int { return len(xs) }
	xs, n := append(xs, 1), len(xs)
	fmt.Println("captured only", see(), n, xs)
}

func shadow(xs ...int) {
	p := &xs
	{
		xs := append(xs, 5)
		q := &xs
		*q = (*q)[1:]
		fmt.Println(xs)
	}
	for _, xs := range xs {
		fmt.Print(xs, " ")
	}
	*p = nil
	fmt.Println(xs == nil, len(xs))
}

func two(xs ...int) func(ys ...int) []int {
	return func(ys ...int) []int { p, q := &xs, &ys; *p = append(*p, *q...); *q = *p; return ys }
}

func bytesOf(b ...byte) string { p := &b; *p = append(*p, "go"...); return string(b) }

func compare(xs ...int) bool { p := &xs; q := &xs; return p == q && p != nil }

func sortIt(xs ...int) { p := &xs; sort.Ints(*p); fmt.Println(xs) }

func typeSwitch(xs ...any) {
	p := any(&xs)
	switch t := p.(type) {
	case *[]any:
		*t = append(*t, "t")
	}
	fmt.Println(xs...)
}

func multi() (int, int) { return 3, 4 }

func pass(xs ...int) { p := &xs; (*p)[0] = 8; fmt.Println(len(*p), xs) }

func main() {
	i := &impl{}
	var a adder = i
	fmt.Println(a.sum(1, 2, 3), *i.last)
	var f fn = func(xs ...string) *[]string { p := &xs; *p = append(*p, "f"); return p }
	fmt.Println(*f("a"), *f())
	fmt.Println(deep(1, 2, 3))
	for _, p := range loop(9) {
		fmt.Print(*p, " ")
	}
	fmt.Println()
	n := 1
	ptrs(&n)
	fmt.Println(n)
	g := [][]int{{1}, {2}}
	nested(g...)
	fmt.Println(g)
	fmt.Println(errs(errors.New("a")), errs())
	swap(5, 1, 2)
	capturedOnly(4)
	shadow(1, 2)
	fmt.Println(two(1)(2, 3))
	fmt.Println(bytesOf('a'), bytesOf([]byte("xy")...), compare(), compare(1))
	s := []int{3, 1, 2}
	sortIt(s...)
	fmt.Println(s)
	typeSwitch(1, nil)
	pass(multi())
	var wg sync.WaitGroup
	wg.Add(1)
	go func(xs ...int) { defer wg.Done(); p := &xs; *p = append(*p, 1); fmt.Println("go", xs) }(s...)
	wg.Wait()
	defer func(xs ...int) { p := &xs; *p = append(*p, 1); fmt.Println("defer", xs) }(1, 2)
	defer pass(s...)
	func() { defer pass(1) }()
	s[0] = 40
}
