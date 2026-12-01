package main

import "fmt"

type In struct{ n int }

func (i In) Get() int { return i.n }

type N int

func (n N) Get() N { return n }

type Out struct {
	in  In
	num N
	arr [2]In
	sl  []N
}

func main() {
	o := Out{in: In{1}, num: 2, arr: [2]In{{3}, {4}}, sl: []N{5}}
	a := o.in.Get
	b := o.num.Get
	c := o.arr[0].Get
	d := o.sl[0].Get
	o.in.n = 10
	o.num = 20
	o.arr[0].n = 30
	o.sl[0] = 50
	fmt.Println(a(), b(), c(), d())
	po := &o
	e := po.in.Get
	g := po.num.Get
	po.in.n = 100
	po.num = 200
	fmt.Println(e(), g())
	m := map[string]N{"k": 7}
	h := m["k"].Get
	m["k"] = 8
	fmt.Println(h())
}
