package main

import (
	"cmp"
	"fmt"
	"slices"
	"sort"
	"sync"
	"sync/atomic"
)

const (
	cInt   = 7
	cFlt   = 2.5
	cStr   = "c"
	cRune  = 'r'
	cCplx  = 2i
	cBool  = true
	cBig   = 1 << 40
	cTyped int8 = 3
)

type any2 = any

type Empty interface{}

type pair struct{ a, b any }

type node struct {
	v    any
	kids []any
	m    map[any]any
	e    Empty
	f    func(any) any
	arr  [2]any
	ch   chan any
}

type stack[T any] struct{ s []T }

func (s *stack[T]) push(v T, more ...T) { s.s = append(append(s.s, v), more...) }

func (s *stack[T]) each(yield func(int, T) bool) {
	for i, v := range s.s {
		if !yield(i, v) {
			return
		}
	}
}

func t(vs ...any) {
	for _, v := range vs {
		fmt.Printf("%T ", v)
	}
	fmt.Println()
}

func id(v any) any { return v }

func two() (any, Empty) { return 1, 2.5 }

func named() (a any, b any2) { a, b = 'x', cInt; return }

func def(v any, d ...any) any {
	if v == nil {
		return 5
	}
	switch v {
	case 1:
		return "one"
	case cStr:
		return cRune
	case 2.5, 'x':
		return cFlt
	}
	return v
}

func generic[T any](v T) any { return v }

func ptr[T any](v T) *T { return &v }

func cond(b bool) any {
	if b {
		return cInt + 1
	}
	return cBig
}

func main() {
	t(1, 1.5, 'a', "s", 2i, true, cInt, cFlt, cStr, cRune, cCplx, cBool, cBig, cTyped, 1<<3, -1, +2.0, ^0, !cBool, cInt+cRune, cInt*cFlt, len("abc"), 'a'+1)
	a := []any{1, 'b', cFlt, cInt << 2, -cInt, "x" + cStr, cBig}
	t(a...)
	a[0] = 9
	a[1], a[2] = cInt, 'c'
	a = append(a, 3, cFlt, 'd')
	a = slices.Insert(a, 0, any(4), any(cRune))
	t(a...)
	m := map[string]any{"a": 1, "b": cRune, "c": cFlt}
	m["d"] = cInt
	m["e"], m["f"] = 1.0, cBig
	km := map[any]string{1: "int", 'k': "rune", cFlt: "float", cStr: "str", cInt: "seven"}
	fmt.Println(km[1], km['k'], km[2.5], km["c"], km[7], km[cInt], km[int32(1)] == "")
	_, ok := km[cInt]
	delete(km, 1)
	fmt.Println(ok, len(km))
	for _, k := range []string{"a", "b", "c", "d", "e", "f"} {
		t(m[k])
	}
	p := pair{1, cFlt}
	p.a = cRune
	q := &pair{b: 5}
	q.a, q.b = cInt, 'z'
	t(p.a, p.b, q.a, q.b)
	n := node{v: 1, kids: []any{2, cFlt}, m: map[any]any{3: 'v'}, e: cInt, f: func(v any) any { return cInt }, arr: [2]any{1: cRune}, ch: make(chan any, 4)}
	n.kids[0], n.arr[0], n.e = 8, cFlt, cRune
	n.m[cRune] = cInt
	n.ch <- 1
	n.ch <- cRune
	n.ch <- cFlt
	select {
	case n.ch <- cInt:
	default:
	}
	t(n.v, n.kids[0], n.kids[1], n.m[3], n.m['r'], n.e, n.f(1), n.arr[0], n.arr[1], <-n.ch, <-n.ch, <-n.ch, <-n.ch)
	x, y := two()
	z, w := named()
	t(x, y, z, w, id(1), id(cRune), def(nil), def(1), def("c"), def(2.5), def('x'), def(cInt), cond(true), cond(false), generic(1), generic(cRune), generic[any](cFlt), *ptr[any](2))
	var e1 any = 1
	var e2, e3 Empty = cRune, cFlt
	var e4 any2
	e4 = cInt
	t(e1, e2, e3, e4)
	fmt.Println(e1 == 1, e2 == 'r', e3 == 2.5, e4 == cInt, 1 == e1, e4 != 7, e1 == int32(1), any(cInt) == e4)
	s := &stack[any]{}
	s.push(1, cFlt, 'q')
	s.push(cBig)
	for _, v := range s.each {
		t(v)
	}
	var v atomic.Value
	v.Store(5)
	t(v.Load(), v.Swap(6))
	var sm sync.Map
	sm.Store(1, cRune)
	sm.Store("k", 2)
	got, found := sm.Load(1)
	_, loaded := sm.LoadOrStore(cInt, 3)
	k7, _ := sm.Load(7)
	t(got, k7)
	fmt.Println(found, loaded)
	pool := sync.Pool{New: func() any { return 1 }}
	t(pool.Get())
	func(a any, b ...any) { t(a); t(b...) }(1, cRune, cFlt)
	defer func(v any) { t(v, recover()) }(cInt)
	f := func() (any, error) { return cRune, nil }
	r, _ := f()
	t(r)
	lits := [...]any{2: 1, 0: 'a'}
	nested := [][]any{{1, 'b'}, {cFlt}}
	mm := map[string]map[any]any{"x": {1: 'm'}}
	mm["x"][2] = 3
	mm["y"] = map[any]any{cRune: 1.0}
	t(lits[0], lits[1], lits[2], nested[0][0], nested[0][1], nested[1][0], mm["x"][1], mm["x"][2], mm["y"]['r'])
	sorted := []any{3, 1, 2}
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].(int) < sorted[j].(int) })
	fmt.Println(sorted, cmp.Compare(1, 2))
	pa := &a[0]
	*pa = cRune
	pp := new(any)
	*pp = 5
	t(*pa, *pp)
	panic(cInt)
}
