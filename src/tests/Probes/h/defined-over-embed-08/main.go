package main

import "fmt"

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }

type base struct{ inner }

type flat base

type plain struct{ v int }

func (p *plain) Set(v int) { p.v = v }

func (p *plain) R6() func(int) {
	f := (*p).Set
	return f
}

func main() {
	q := &flat{}
	g := (*q).Set
	g(20)
	fmt.Println("local", q.v)
	r := &plain{}
	r.R6()(21)
	fmt.Println("R6", r.v)
}
