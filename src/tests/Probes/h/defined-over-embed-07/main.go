package main

import "fmt"

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }

type base struct{ inner }

type flat base

func (d *flat) R4() func(int) {
	f := (*d).Set
	return f
}

func (d *flat) R4i() func(int) {
	f := d.Set
	return f
}

func (d *flat) C4(v int) { (*d).Set(v) }

func (d *flat) R5() func(int) {
	f := (*d).inner.Set
	return f
}

func main() {
	p := &flat{}
	q := &flat{}
	g := (*q).Set
	g(20)
	fmt.Println("local", q.v)
	(*q).Set(21)
	fmt.Println("localcall", q.v)
	p.C4(22)
	fmt.Println("C4", p.v)
	p.R5()(23)
	fmt.Println("R5", p.v)
	p.R4()(18)
	fmt.Println("R4", p.v)
	p.R4i()(19)
	fmt.Println("R4i", p.v)
}
