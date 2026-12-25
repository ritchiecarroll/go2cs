package main

import (
	"fmt"

	"P3N2A/lib"
)

type point struct{ x int }

func (p *point) Move(d int) { p.x += d }

func (p *point) Safe(tag string) {
	if p == nil {
		fmt.Println(tag, "nil point")
		return
	}
	fmt.Println(tag, "point", p.x)
}

func (p *point) Get() int { return p.x }

func (p *point) Sum(ds ...int) {
	for _, d := range ds {
		p.x += d
	}
}

func (p *point) Later(c chan<- int) { c <- p.x }

func (p *point) Ping(c chan<- string) {
	if p == nil {
		c <- "spawned nil point"
		return
	}
	c <- "spawned point"
}

type outer struct{ *point }

type mid struct{ *point }

type viaPtr struct{ *mid }

type midv struct{ point }

type ptrThenValue struct{ *midv }

type P = point

type aliased struct{ *P }

type gpoint[T any] struct{ v []T }

func (g *gpoint[T]) Add(v T) { g.v = append(g.v, v) }

type gouter[T any] struct{ *gpoint[T] }

// Counter is named like the foreign type it embeds by pointer.
type Counter struct{ *lib.Counter }

type counted struct{ *lib.Counter }

type wrap struct{ *counted }

type holder struct{ o outer }

func (h holder) run() { defer h.o.Move(100) }

func get(p *point) outer { return outer{p} }

func nilSafe() {
	var o outer
	defer o.Safe("deferred")
	fmt.Println("nilSafe body")
}

func nilGo() {
	var o outer
	c := make(chan string)
	go o.Ping(c)
	fmt.Println(<-c)
}

func nilDeref() {
	defer func() { fmt.Println("nilDeref recovered:", recover() != nil) }()
	var o outer
	defer o.Move(1)
	fmt.Println("nilDeref body ran")
}

func nilMid() {
	defer func() { fmt.Println("nilMid recovered:", recover() != nil) }()
	var v viaPtr
	defer v.Move(1)
	fmt.Println("nilMid body ran")
}

func twoPtrs(v viaPtr) { defer v.Move(3) }

func ptrValue(v ptrThenValue) { defer v.Move(4) }

func callBase(p *point) { defer get(p).Move(5) }

func indexBase(arr []outer, m map[string]outer) {
	defer arr[1].Move(6)
	defer m["k"].Move(7)
}

func chain(h *holder) { defer h.o.Move(8) }

func loop(o outer) {
	for i := 1; i <= 3; i++ {
		defer o.Move(i)
	}
}

func alias(a aliased) { defer a.Move(9) }

func generic(g gouter[int]) {
	defer g.Add(2)
	g.Add(1)
}

func sameName(c Counter) {
	defer c.Add(10)
	c.Add(1)
}

func twoHops(w wrap) { defer w.Add(20) }

func results(o outer) {
	defer o.Get()
	defer o.Sum(1, 2, 3)
	xs := []int{10, 20}
	defer o.Sum(xs...)
	xs[0] = 1000
}

func ptrRebound(op *outer, other *point) {
	defer op.Move(50)
	op.point = other
}

func main() {
	nilSafe()
	nilGo()
	nilDeref()
	nilMid()

	a := viaPtr{&mid{&point{1}}}
	twoPtrs(a)
	b := ptrThenValue{&midv{point{1}}}
	ptrValue(b)
	fmt.Println(a.x, b.x)

	p := &point{}
	callBase(p)
	arr := []outer{{&point{}}, {&point{}}}
	m := map[string]outer{"k": {&point{}}}
	indexBase(arr, m)
	h := &holder{outer{&point{}}}
	chain(h)
	h.run()
	fmt.Println(p.x, arr[1].x, m["k"].x, h.o.x)

	o := outer{&point{}}
	loop(o)
	al := aliased{&point{}}
	alias(al)
	g := gouter[int]{&gpoint[int]{}}
	generic(g)
	fmt.Println(o.x, al.x, g.v)

	c := Counter{&lib.Counter{}}
	sameName(c)
	w := wrap{&counted{&lib.Counter{}}}
	twoHops(w)
	ch := make(chan int)
	go c.Report(ch)
	n1 := <-ch
	go w.Report(ch)
	fmt.Println(n1, <-ch)

	r := outer{&point{}}
	results(r)
	other := &point{}
	op := &outer{&point{}}
	first := op.point
	ptrRebound(op, other)
	go r.Later(ch)
	fmt.Println(r.x, first.x, other.x, <-ch)
}
