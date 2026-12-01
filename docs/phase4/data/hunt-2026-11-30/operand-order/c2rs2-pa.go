package main

import "fmt"

var trace []string

func note(s string)     { trace = append(trace, s) }
func g() (int, int)     { note("g"); return 1, 2 }
func f(a, b int) int    { note("f"); return a + b }
func idx() int          { note("idx"); return 0 }
func li() int           { note("li"); return 0 }
func cond() bool        { note("cond"); return true }
func mk() map[int]int   { note("mk"); return map[int]int{3: 7} }
func k2() int           { note("k2"); return 3 }
func wrap(a, b int) any { note("wrap"); return a + b }
func mkch(a, b int) chan int {
	note("mkch")
	c := make(chan int, 1)
	c <- a + b
	return c
}
func show(name string, vs ...any) {
	fmt.Println(name, trace, vs)
	trace = nil
}

type S struct {
	m  map[int]int
	ok bool
}

func main() {
	m := map[int]int{3: 7}
	mm := map[int]map[int]int{3: {3: 8}}
	chs := []chan int{nil, nil, nil, make(chan int, 4)}
	ifs := []any{0, 0, 0, 5}
	arr := []int{0, 0}
	oks := []bool{false}
	var s S

	// stores with calls on the left
	arr[li()], oks[0] = m[idx()+f(g())]
	show("left index store", arr[0], oks[0])
	s.m = m
	arr[li()], s.ok = s.m[idx()+f(g())]
	show("left index and field store", arr[0], s.ok)
	chs[3] <- 9
	arr[li()], oks[li()] = <-chs[idx()+f(g())]
	show("left stores, receive", arr[0], oks[0])
	p := &arr[1]
	*p, oks[li()] = ifs[idx()+f(g())].(int)
	show("left deref, assertion", arr[1], oks[0])

	// operand forms
	v, ok := mk()[idx()+f(g())]
	show("map from a call", v, ok)
	v, ok = mm[idx()+f(g())][k2()]
	show("nested index", v, ok)
	v, ok = (m[f(g())])
	show("parenthesized, nothing to order", v, ok)
	_, ok = m[idx()+f(g())]
	show("blank value", ok)
	v, _ = m[idx()+f(g())]
	show("blank ok", v)
	r, rok := <-mkch(idx(), f(g()))
	show("receive from a call", r, rok)
	n, nok := wrap(idx(), f(g())).(int)
	show("assertion on a call", n, nok)
	v, ok = m[f(g())+f(g())-3]
	show("two spreads", v, ok)
	k := 3
	v, ok = m[k+f(g())-3]
	show("local read", v, ok)

	// init statements
	if w, wok := m[idx()+f(g())]; wok {
		show("if init", w)
	}
	if !cond() {
		show("never")
	} else if w, wok := m[idx()+f(g())]; wok {
		show("else if init", w)
	}
	if cond() {
		show("first arm taken")
	} else if w, wok := m[idx()+f(g())]; wok {
		show("never", w)
	}
	show("after the chain")
	switch w, wok := m[idx()+f(g())]; {
	case wok:
		show("switch init", w)
	}
	i := 0
	for w, wok := m[idx()+f(g())]; wok && i < 2; w, wok = m[idx()+f(g())] {
		i++
		show("for body", w, i)
	}
	show("after for")
	func() {
		w, wok := m[idx()+f(g())]
		show("in a literal", w, wok)
	}()
	var y, yok = m[idx()+f(g())]
	show("var declaration", y, yok)
	var z, zok = m[f(g())]
	show("var declaration, nothing to order", z, zok)
}
