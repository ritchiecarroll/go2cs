package main

import "fmt"

type chainBase struct {
	n int
	a [2]int
	s struct{ x int }
	o chainOther
}

type chainOther struct{ v int }

func (o *chainOther) Inc() { o.v++ }

type ChainMid struct{ *chainBase }

type ChainOuter struct{ ChainMid }

type chainItem struct {
	mid ChainMid
	arr [2]ChainMid
	out ChainOuter
}

type chainEmb struct{ ChainMid }

type chainHolder struct{ items [2]chainItem }

var chainKept *int

func chainInc(p *int) { *p++; chainKept = p }

func chainLocal(b *chainBase) {
	var r [2]chainItem
	r[1].mid = ChainMid{b}
	p := &r[1].mid.n
	*p += 100
	fmt.Println("local", b.n, r[1].mid.n, chainKept == p)
}

func chainFields(b *chainBase) {
	var r [2]chainItem
	r[0].out.ChainMid = ChainMid{b}
	chainInc(&r[0].out.n)
	chainInc(&r[0].out.ChainMid.n)
	chainInc(&r[0].out.a[1])
	chainInc(&r[0].out.s.x)
	r[0].out.o.Inc()
	fmt.Println("chain", b.n, b.a, b.s, b.o)
}

func chainInner(b *chainBase) {
	var r [2]chainItem
	r[0].arr[1] = ChainMid{b}
	chainInc(&r[0].arr[1].n)
	fmt.Println("inner", b.n)
}

func chainNested(b *chainBase) {
	var m [2][2]chainItem
	m[1][0].mid = ChainMid{b}
	chainInc(&m[1][0].mid.n)
	fmt.Println("nested", b.n)
}

func chainEmbedded(b *chainBase) {
	var r [2]chainEmb
	r[1].ChainMid = ChainMid{b}
	chainInc(&r[1].ChainMid.n)
	chainInc(&r[1].n)
	fmt.Println("embedded", b.n)
}

func chainInHolder(b *chainBase) {
	var x chainHolder
	x.items[1].mid = ChainMid{b}
	chainInc(&x.items[1].mid.n)
	fmt.Println("holder", b.n)
}

func (h chainHolder) value() {
	chainInc(&h.items[1].mid.n)
	fmt.Println("value", h.items[1].mid.n)
}

func (h *chainHolder) pointer() {
	chainInc(&h.items[1].mid.n)
	fmt.Println("pointer", h.items[1].mid.n)
}

func chainResult(b *chainBase) (r [2]chainItem) {
	r[1].mid = ChainMid{b}
	chainInc(&r[1].mid.n)
	return
}

func chainParam(r [2]chainItem) { chainInc(&r[1].mid.n) }

func chainLoops(b *chainBase) {
	var x chainItem
	x.mid = ChainMid{b}
	for _, r := range [][2]chainItem{{x, x}, {x, x}} {
		chainInc(&r[1].mid.n)
	}
	for r := [2]chainItem{x, x}; r[0].mid.n < 1000; {
		chainInc(&r[1].mid.n)
		*(&r[1].mid.n) = 1000
	}
	fmt.Println("loops", b.n)
}

func chainOrder(b *chainBase) {
	var r [2]chainItem
	r[1].mid = ChainMid{b}
	i := 0
	next := func() int { i++; return i }
	p := &r[next()].mid.n
	r[1].mid = ChainMid{&chainBase{n: -1}}
	*p = 7
	fmt.Println("order", b.n, r[1].mid.n, i)
}

func chainClosure(b *chainBase) {
	var r [2]chainItem
	r[1].mid = ChainMid{b}
	f := func() *int { return &r[1].mid.n }
	r[1].mid = ChainMid{&chainBase{n: 50}}
	*f()++
	fmt.Println("closure", b.n, r[1].mid.n)
}

func chainFails() {
	defer func() { fmt.Println("nil", recover() != nil) }()
	var r [2]chainItem
	*(&r[1].mid.n) = 1
}

func chainGeneric[T any](b *chainBase, v T) {
	var r [2]struct {
		mid ChainMid
		v   T
	}
	r[1].mid = ChainMid{b}
	chainInc(&r[1].mid.n)
	fmt.Println("generic", b.n)
}

// elementChains takes the address of a field behind an embedded pointer, with fields between it and an array element.
// The local array has no box, since the address leaves it through that pointer (issue 134).
func elementChains() {
	b := &chainBase{n: 1}
	chainLocal(b)
	chainFields(b)
	chainInner(b)
	chainNested(b)
	chainEmbedded(b)
	chainInHolder(b)
	h := chainHolder{}
	h.items[1].mid = ChainMid{b}
	h.value()
	h.pointer()
	fmt.Println(chainResult(b)[1].mid.n)
	chainParam(h.items)
	chainLoops(b)
	chainOrder(b)
	chainClosure(b)
	chainFails()
	chainGeneric(b, "x")
	fmt.Println(b.n)
}
