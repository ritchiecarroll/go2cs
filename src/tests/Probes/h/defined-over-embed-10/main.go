package main

import "fmt"

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }

type base struct{ inner }

type flat base

type plain struct{ v int }

func (p *plain) Set(v int) { p.v = v }

func (p *plain) W1() func(int) {
	f := p.Set
	return f
}

func (p *plain) W2() func(int) {
	return func(v int) { (*p).Set(v) }
}

func main() {
	q := &flat{}
	g := (*q).Set
	g(20)
	fmt.Println("local promoted", q.v)
	r := &plain{}
	h := (*r).Set
	h(21)
	fmt.Println("local plain", r.v)
	r.W1()(22)
	fmt.Println("W1", r.v)
	r.W2()(23)
	fmt.Println("W2", r.v)
}
