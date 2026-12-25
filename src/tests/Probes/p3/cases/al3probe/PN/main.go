package main

import (
	"fmt"
	"os"
	"strings"
	"unsafe"
)

type point struct{ x, y int }

func (p *point) Move(d int) { p.x += d }
func (p point) Sum() int    { return p.x + p.y }

type fields struct {
	fn  func() int
	add func(int) int
	vf  func(...int) int
	out func(*int)
}

type inner struct{ f fields }

type outer struct {
	in  inner
	pin *inner
	fields
}

type named func(int) int

func (n named) Twice(v int) int { return n(n(v)) }

func double(v int) int    { return v * 2 }
func gen[T any](v T) T    { return v }
func pair() (int, string) { return 1, "p" }
func variadic(ns ...int) int {
	t := 0
	for _, n := range ns {
		t += n
	}
	return t
}
func pkgSend(c chan<- int, v int) { c <- v }

var pkgFn = func(v int) int { return v + 100 }

func values() string {
	local := func(v int) int { return v + 1 }
	captured := 10
	clo := func() int { captured++; return captured }
	f := fields{fn: clo, add: local, vf: variadic, out: func(p *int) { *p = 9 }}
	o := outer{in: inner{f}, pin: &inner{f}, fields: f}
	po := &o
	var nm named = double
	a := (local)(1)
	b := (double)(2)
	c := (pkgFn)(3)
	d := (clo)()
	e := (f.fn)()
	g := (o.in.f.add)(4)
	h := (o.pin.f.add)(5)
	i := (po.in.f.fn)()
	j := (o.add)(6)
	k := (po.fields.add)(7)
	l := (nm)(8)
	m := (nm.Twice)(1)
	n := gen(9)
	q := gen("s")
	r, s := (pair)()
	t := (variadic)(1, 2, 3)
	u := (f.vf)([]int{4, 5}...)
	var w int
	(f.out)(&w)
	x := (strings.ToUpper)("q") + (strings.Repeat)("ab", 2)
	y := (fmt.Sprint)((double)((local)(1)), (strings.ToLower)("Z"))
	return fmt.Sprint(a, b, c, d, e, g, h, i, j, k, l, m, n, q, r, s, t, u, w, x, y)
}

func methodExprs() string {
	p := point{1, 2}
	pp := &p
	a := (point.Sum)(p)
	((*point).Move)(pp, 5)
	b := (named.Twice)(double, 3)
	return fmt.Sprint(a, b, p)
}

func builtins() (out string) {
	s := []int{1, 2, 3}
	m := map[string]int{"a": 1, "b": 2}
	ch := make(chan int, 1)
	a := (len)(s) + (cap)(s)
	s = (append)(s, 4, 5)
	t := (make)([]int, 2)
	n := (copy)(t, s)
	(delete)(m, "a")
	p := (new)(int)
	*p = (min)(3, 1) + (max)(2, 8)
	(close)(ch)
	_, ok := <-ch
	c := (complex)(1, 2)
	r := (real)(c) + (imag)(c)
	sz := (unsafe.Sizeof)(int32(0))
	defer func() { out = fmt.Sprint(a, s, t, n, len(m), *p, ok, r, sz, (recover)()) }()
	(clear)(m)
	(panic)("boom")
}

func stmts() (out string) {
	var log []string
	c := make(chan int, 1)
	local := func(v int) { c <- v }
	f := fields{add: func(v int) int { c <- v * 10; return v }, fn: func() int { log = append(log, "fn"); return 0 }}
	o := outer{in: inner{f}}
	note := func(s string) { log = append(log, s) }
	defer func() { out = strings.Join(log, ",") }()
	defer (note)("d1")
	defer (f.fn)()
	defer (o.in.f.fn)()
	defer (fmt.Fprintln)(os.Stdout, "deferred println")
	defer (double)(1)
	go (local)(1)
	note(fmt.Sprint(<-c))
	go (f.add)(2)
	note(fmt.Sprint(<-c))
	go (o.in.f.add)(3)
	note(fmt.Sprint(<-c))
	go (pkgSend)(c, 4)
	note(fmt.Sprint(<-c))
	go (close)(c)
	_, ok := <-c
	note(fmt.Sprint(ok))
	v := 5
	defer (note)(fmt.Sprint("v", v))
	v = 6
	if (double)(v) > 10 {
		note("if")
	}
	for i := 0; i < (double)(1); i++ {
		note("for")
	}
	switch (double)(2) {
	case 4:
		note("sw")
	}
	return "early"
}

func deferBuiltins() string {
	m := map[string]int{"k": 1}
	c2 := make(chan int)
	go func() {
		defer (close)(c2)
		defer (delete)(m, "k")
	}()
	_, ok := <-c2
	return fmt.Sprint(len(m), ok)
}

func shadow() string {
	MyInt := func(v int) int { return v + 1 }
	point := double
	return fmt.Sprint((MyInt)(1), (point)(2))
}

func main() {
	fmt.Println(values())
	fmt.Println(methodExprs())
	fmt.Println(builtins())
	fmt.Println(stmts())
	fmt.Println(deferBuiltins())
	fmt.Println(shadow())
}
