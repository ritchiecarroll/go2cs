package main

import "fmt"

type point struct{ x int }

func (p *point) Move(d int) { p.x += d }

func (p *point) AddGet(d int) int { p.x += d; return p.x }

func (p *point) Later(c chan<- int) { c <- p.x }

type outer struct{ *point }

type mid struct{ *point }

type viaPtr struct{ *mid }

type holder struct{ o outer }

func (o outer) valRecv() { defer o.Move(1) }

func (o *outer) ptrRecv() {
	defer o.Move(2)
	o.point = &point{50}
}

func (h *holder) field() {
	defer h.o.Move(3)
	h.o = outer{&point{60}}
}

var pkg = outer{&point{}}

func pkgVar() {
	defer pkg.Move(4)
	pkg = outer{&point{70}}
}

func closure() {
	o := outer{&point{}}
	func() { defer o.Move(5) }()
	fmt.Println("closure", o.x)
}

func localPtr() {
	op := &outer{&point{}}
	first := op.point
	defer func() { fmt.Println("localPtr", first.x, op.x) }()
	defer op.Move(6)
	op.point = &point{80}
}

func midRebind(v viaPtr) {
	first := v.mid.point
	defer func() { fmt.Println("midRebind", first.x, v.x) }()
	defer v.Move(7)
	v.mid = &mid{&point{90}}
}

func innerRebind(v viaPtr) {
	first := v.mid.point
	defer func() { fmt.Println("innerRebind", first.x, v.x) }()
	defer v.Move(8)
	v.mid.point = &point{100}
}

func escaping() {
	o := outer{&point{}}
	p := &o
	first := o.point
	defer func() { fmt.Println("escaping", first.x, o.x) }()
	defer o.Move(9)
	p.point = &point{110}
}

func array() {
	var arr [2]outer
	arr[0] = outer{&point{}}
	first := arr[0].point
	defer func() { fmt.Println("array", first.x, arr[0].x) }()
	defer arr[0].Move(10)
	arr[0] = outer{&point{120}}
}

func star() {
	op := &outer{&point{}}
	pp := &op
	first := op.point
	defer func() { fmt.Println("star", first.x, (*pp).x) }()
	defer (*pp).Move(11)
	*pp = &outer{&point{130}}
}

func withResult() {
	o := outer{&point{}}
	defer func() { fmt.Println("withResult", o.x) }()
	defer o.AddGet(12)
}

func goLoop() {
	os := []outer{{&point{1}}, {&point{2}}, {&point{3}}}
	ch := make(chan int)
	sum := 0
	for _, o := range os {
		go o.Later(ch)
	}
	for range os {
		sum += <-ch
	}
	fmt.Println("goLoop", sum)
}

func deferLoop() {
	os := []outer{{&point{}}, {&point{}}}
	defer func() { fmt.Println("deferLoop", os[0].x, os[1].x) }()
	for i, o := range os {
		defer o.Move(i + 13)
	}
}

func ifInit(mk func() outer) {
	if o := mk(); o.point != nil {
		defer o.Move(15)
		defer func() { fmt.Println("ifInit", o.x) }()
	}
}

func main() {
	o := outer{&point{}}
	o.valRecv()
	q := &outer{&point{}}
	first := q.point
	q.ptrRecv()
	h := &holder{outer{&point{}}}
	hf := h.o.point
	h.field()
	pf := pkg.point
	pkgVar()
	fmt.Println(o.x, first.x, q.x, hf.x, h.o.x, pf.x, pkg.x)
	closure()
	localPtr()
	midRebind(viaPtr{&mid{&point{}}})
	innerRebind(viaPtr{&mid{&point{}}})
	escaping()
	array()
	star()
	withResult()
	goLoop()
	deferLoop()
	ifInit(func() outer { return outer{&point{}} })
}
