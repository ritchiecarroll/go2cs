package main

import "fmt"

type point struct{ x int }

func (p *point) Get() int { fmt.Println("get", p.x); return p.x }

func (p *point) Add(d int) int { p.x += d; return p.x }

type outer struct{ *point }

type mid struct{ *outer }

func viaPtr(op *outer, other *point) {
	defer op.Get()
	op.point = other
}

func viaPtrArg(op *outer, other *point) {
	defer op.Add(5)
	op.point = other
}

func viaValue(o outer, other *point) {
	defer o.Get()
	o.point = other
}

func viaElem(os []outer, other *point) {
	defer os[0].Get()
	os[0].point = other
}

func viaTwo(m mid, other *point) {
	defer m.Get()
	m.outer.point = other
}

func goPtr(op *outer, done chan int) {
	go op.Get()
}

func main() {
	viaPtr(&outer{&point{1}}, &point{2})
	viaPtrArg(&outer{&point{1}}, &point{2})
	viaValue(outer{&point{1}}, &point{2})
	viaElem([]outer{{&point{1}}}, &point{2})
	viaTwo(mid{&outer{&point{1}}}, &point{2})
}

func nilEmbed() {
	defer func() { fmt.Println("recovered:", recover() != nil) }()
	o := outer{}
	defer o.Get()
	fmt.Println("past the defer")
}

func nilOuter() {
	defer func() { fmt.Println("recovered:", recover() != nil) }()
	var op *outer
	defer op.Get()
	fmt.Println("past the defer")
}

func init() {
	nilEmbed()
	nilOuter()
}
