package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"unsafe"
)

// A blank target beside another changes no order: the calls of the targets run, then the values, then the stores.

type shelf struct {
	a    [3]int
	s    []int
	f    int
	next *shelf
	err  error
	any  any
	get  func(int) int
}

func say(s string, n int) int              { fmt.Print(s, " "); return n }
func show(s []int) int                     { fmt.Print(s, " "); return len(s) }
func both(s string) (int, int)             { fmt.Print(s, " "); return 7, 8 }
func filled(n int) chan int                { c := make(chan int, 1); c <- n; return c }
func noError() error                       { return nil }
func keyed[K comparable](m map[K]int, _ K) { fmt.Print(len(m), " ") }
func (t *shelf) at(s string) *shelf        { fmt.Print(s, " "); return t }
func (t shelf) plus(n int) int             { return t.f + n }
func (t *shelf) add(n int) int             { t.f += n; return t.f }

type code struct{ n int }

func (e code) Error() string { return fmt.Sprint("code", e.n) }

type fault struct{ n int }

func (p *fault) Error() string { return fmt.Sprint("fault", p.n) }

type label string

const wide = 1 << 40

var shared int

func blankElement() {
	var a [3]int
	s := make([]int, 3)
	m := map[int]int{}
	t := &shelf{s: make([]int, 3)}
	_, a[say("left", 1)] = say("right", 5), 1
	fmt.Println(a)
	a[say("left", 2)], _ = say("right", 5), 1
	fmt.Println(a)
	_, a[say("left", 2)] = 5, say("right", 6)
	fmt.Println(a)
	_, s[say("left", 1)] = say("right", 5), 1
	fmt.Println(s)
	_, m[say("left", 1)] = say("right", 5), 1
	fmt.Println(m)
	_, t.at("left").f = say("right", 5), 1
	fmt.Println(t.f)
	_, *(&t.at("left").f) = say("right", 5), 2
	fmt.Println(t.f)
	_, t.at("left").a[say("index", 1)] = say("right", 5), 2
	fmt.Println(t.a)
	_, _, a[say("left", 1)] = say("right", 5), say("mid", 6), 3
	fmt.Println(a)
	_, a[say("left", 1)], _ = say("right", 5), 9, say("last", 6)
	fmt.Println(a)
	_, a[say("left", 0)] = both("right")
	fmt.Println(a)
	_, a[say("left", 1)] = a[say("right", 0)], a[0]
	fmt.Println(a)
	c := filled(4)
	_, a[say("left", 1)] = say("right", 1), <-c
	fmt.Println(a)
	_, a[say("left", 1)] = <-filled(3), <-filled(5)
	fmt.Println(a)
}

func blankValue() {
	var a [3]int
	t := &shelf{f: 1}
	x, y := 1, 2
	_, x = func() int { return 4 }, 5
	_, a[say("left", 0)] = func(n int) int { return n }, say("right", 2)
	_, a[say("left", 1)] = say, say("right", 3)
	_, a[say("left", 2)] = t.plus, say("right", 4)
	fmt.Println(x, a)
	_, a[say("left", 0)] = t.add, say("right", 5)
	_, a[say("left", 1)] = strings.ToUpper, say("right", 6)
	_, a[say("left", 2)] = keyed[int], say("right", 7)
	fmt.Println(a)
	_, a[say("left", 0)] = "text", say("right", 8)
	_, a[say("left", 1)] = 1.5, say("right", 9)
	_, a[say("left", 2)] = 'x', say("right", 10)
	fmt.Println(a)
	_, a[say("left", 0)] = wide, say("right", 11)
	_, a[say("left", 1)] = 1i, say("right", 12)
	_, a[say("left", 2)] = noError(), say("right", 13)
	fmt.Println(a)
	_, a[say("left", 0)] = []int(nil), say("right", 14)
	_, a[say("left", 1)] = (*shelf)(nil), say("right", 15)
	_, a[say("left", 2)] = struct{ q int }{4}, say("right", 16)
	fmt.Println(a)
	_, a[say("left", 0)] = [2]int{1, 2}, say("right", 17)
	_, a[say("left", 1)] = map[string]int{"k": 1}, say("right", 18)
	_, a[say("left", 2)] = unsafe.Pointer(t), say("right", 19)
	fmt.Println(a)
	_, a[say("left", 0)] = a, say("right", 20)
	_, a[say("left", 1)] = &a, say("right", 21)
	_, a[say("left", 2)] = &x, say("right", 22)
	fmt.Println(a)
	_, a[say("left", 0)] = x < y, say("right", 23)
	_, a[say("left", 1)] = *t, say("right", 24)
	_, a[say("left", 2)] = (func())(nil), say("right", 25)
	fmt.Println(a)
}

func blankBesideTypes() {
	t := &shelf{f: 1}
	_, t.err = say("one", 1), code{2}
	fmt.Println(t.err)
	_, t.err = say("one", 1), &fault{3}
	fmt.Println(t.err)
	_, t.any = say("one", 1), "any"
	fmt.Println(t.any)
	_, t.any = say("one", 1), 7
	fmt.Println(t.any)
	_, t.any, t.next = say("one", 1), nil, nil
	fmt.Println(t.any, t.next)
	_, t.get = say("one", 1), t.plus
	fmt.Println(t.get(1))
	_, t.get = say("one", 1), func(n int) int { return n * 2 }
	fmt.Println(t.get(4))
	var l label
	_, l = say("one", 1), "name"
	str, _ := "", 0
	str, _ = "str", say("two", 2)
	fmt.Println(l, str)
	var narrow uint8
	_, narrow = say("one", 1), 200
	_, narrow = 1, narrow+100
	var half float32
	_, half = 1, 0.1
	fmt.Println(narrow, half)
	var r io.Reader
	_, r = say("one", 1), strings.NewReader("r")
	fmt.Println(r != nil)
	var rows [2][2]int
	row := [2]int{1, 2}
	_, rows[say("left", 1)] = say("right", 1), row
	row[0] = 9
	fmt.Println(rows)
	_, shared = say("one", 1), 3
	fmt.Println(shared)
	m := map[string][]int{}
	_, m["k"] = say("one", 1), []int{1}
	_, m["k"][say("left", 0)] = say("right", 1), 2
	mm := map[string]map[string]int{"a": {}}
	_, mm["a"]["b"] = say("one", 1), 2
	fmt.Println(m, mm)
}

// Two targets and a blank, and a value that reads what the statement stores.
func blankStores() {
	i, x, y := 0, 1, 2
	s := make([]int, 3)
	_, i, s[i] = 1, 2, 3
	fmt.Println(i, s)
	q := s
	_, s[0], x = 1, 8, q[0]
	fmt.Println(s, x)
	p := &x
	_, *p, y = 1, 6, x
	fmt.Println(x, y)
	x, _, y = y, 1, x
	fmt.Println(x, y)
	t := &shelf{f: 1}
	old := t
	_, t, t.f = 1, &shelf{f: 2}, 12
	fmt.Println(t.f, old.f)
	s[0], _ = 4, show(s)
	fmt.Println(s)
	_, s[1] = show(s), 5
	fmt.Println(s)
	defer func() { fmt.Println(recover() != nil, s) }()
	var none *shelf
	s[2], _ = 4, none.f
}

func blankGeneric[K comparable, V any](m map[K]V, k K, v V, f func() V) (z V, err error) {
	_, m[k] = f(), v
	_, z = v, m[k]
	z, _ = m[k], f()
	_, err = f(), code{4}
	_, _ = f(), errors.New("dropped")
	return
}

func blankClauses() {
	i, x := 0, 0
	for i, _ = 0, say("init", 1); i < 2; _, i = say("post", 1), i+1 {
		fmt.Print(i, " ")
	}
	if _, x = say("if", 1), 2; x == 2 {
		fmt.Println(x)
	}
	switch _, x = say("switch", 1), 3; x {
	case 3:
		fmt.Println(x)
	}
	func(_ int) { _, x = say("literal", 1), 4 }(0)
	fmt.Println(x)
	_, _ = say("both", 1), say("blank", 2)
	fmt.Println()
}

func blanks() {
	blankElement()
	blankValue()
	blankBesideTypes()
	blankStores()
	m := map[string]int{}
	fmt.Println(blankGeneric(m, "k", 3, func() int { return say("f", 4) }))
	fmt.Println(m)
	blankClauses()
}
