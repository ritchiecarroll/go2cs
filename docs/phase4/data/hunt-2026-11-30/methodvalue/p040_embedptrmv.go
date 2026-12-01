package main

import "fmt"

type Counter struct{ n int }

func (c Counter) Get() int { return c.n }
func (c *Counter) Inc()    { c.n++ }

type W struct{ *Counter }

type V struct{ Counter }

type Getter interface{ Get() int }

func main() {
	w := W{&Counter{1}}
	f := w.Get
	g := w.Inc
	w.Counter.n = 9
	g()
	fmt.Println(f(), w.n)
	w.Counter = &Counter{100}
	g()
	fmt.Println(w.n)
	v := V{Counter{5}}
	h := v.Get
	k := v.Inc
	v.n = 50
	k()
	fmt.Println(h(), v.n)
	var gi Getter = v
	v.n = 7
	fmt.Println(gi.Get())
	var gp Getter = &v
	v.n = 8
	fmt.Println(gp.Get())
	pv := &v
	m := pv.Get
	pv.n = 99
	fmt.Println(m())
	me := (*V).Get
	fmt.Println(me(pv))
}
