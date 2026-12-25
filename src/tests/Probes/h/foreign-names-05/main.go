package main

import "fmt"

type Elem struct{ v int }

type inner struct{ e Elem }

func (i inner) Elem() Elem { return i.e }

type m1 struct {
	inner
	tag string
}

type d1 m1

func main() {
	var d d1
	d.e = Elem{7}
	var m m1
	m.e = Elem{3}
	h := m1.Elem
	hp := (*m1).Elem
	var x interface{ Elem() Elem } = m
	fmt.Println(d.Elem().v, h(m).v, hp(&m).v, x.Elem().v, m.Elem().v)
}
