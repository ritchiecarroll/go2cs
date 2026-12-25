package main

import (
	"fmt"
	"sync"
)

type inner struct{ v int }

func (i *inner) Set(v int)               { i.v = v }
func (i *inner) Add(n int) *inner        { i.v += n; return i }
func (i *inner) Sig(v int, ch chan bool) { i.v = v; ch <- true }
func (i inner) Get() int                 { return i.v }

type base struct{ inner }

type defined struct{ base }

type flat base

type holder struct {
	d   flat
	arr [2]flat
}

func call(f func(int), v int) { f(v) }

func (d *defined) R1() func(int) { return (*d).base.inner.Set }
func (d *defined) D1(v int)      { defer (*d).base.inner.Set(v) }

type lk struct{ sync.Mutex }
type dlk lk

func main() {
	dp := &defined{}
	hp := &holder{}

	dp.v = 8
	f := (*dp).base.inner.Set
	f(9)
	fmt.Println("mv2", dp.v)

	hp.d.v = 11
	h := (*hp).d.inner.Set
	h(12)
	fmt.Println("mv2h", hp.d.v)

	call((*dp).base.inner.Set, 13)
	fmt.Println("arg", dp.v)

	func() { defer (*dp).base.inner.Set(14) }()
	fmt.Println("defer", dp.v)

	ch := make(chan bool)
	go (*dp).base.inner.Sig(80, ch)
	<-ch
	fmt.Println("go", dp.v)

	dp.v = 0
	(*dp).base.inner.Add(1)
	r := (*dp).base.inner.Add(1)
	_ = r
	(*hp).d.inner.Add(1)
	fmt.Println("add", dp.v, hp.d.v)

	(*dp).base.inner.Set(6)
	fmt.Println("void", dp.v)

	p := &flat{}
	(*(p)).inner.Add(1)
	fmt.Println("paren", p.v)

	var d flat
	(*&d).inner.Add(1)
	g := (*&d).inner.Set
	g(15)
	fmt.Println("staramp", d.v)

	dp.R1()(16)
	fmt.Println("R1", dp.v)
	dp.D1(17)
	fmt.Println("D1", dp.v)

	// controls, one field down
	(*p).inner.Set(1)
	pf := (*p).inner.Set
	pf(2)
	fmt.Println("ctl", p.v)
	(*hp).d.Set(3)
	fmt.Println("ctlh", hp.d.v)

	var dl dlk
	(&dl).Lock()
	dl.Unlock()
	fmt.Println("dlk ok")
}
