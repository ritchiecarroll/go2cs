package main

import "fmt"

type point struct{ x int }

func (p *point) Show() { fmt.Println("show", p.x) }

type outer struct{ *point }

type midv struct{ point }

type ptrThenValue struct{ *midv }

func a() {
	o := outer{&point{1}}
	f := o.Show
	o.point = &point{2}
	f()
}

func b() {
	t := ptrThenValue{&midv{point{1}}}
	f := t.Show
	t.midv = &midv{point{2}}
	f()
}

func main() {
	a()
	b()
}
