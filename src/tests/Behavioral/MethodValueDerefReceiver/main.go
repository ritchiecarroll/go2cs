// The receiver of a pointer method written as `(*p)`: method values, calls, defer and go through it.
package main

import (
	"fmt"
	"sync/atomic"
)

type inner struct{ w int }

func (i *inner) SetW(w int) { i.w = w }
func (i inner) GetW() int   { return i.w }

type plain struct {
	v int
	inner
	in inner
	n  atomic.Int32
}

var kept *plain

func (p *plain) Set(v int)          { p.v = v }
func (p plain) Get() int            { return p.v }
func (p *plain) Keep(v int)         { p.v = v; kept = p }
func (p *plain) Add(v int) *plain   { p.v += v; return p }
func (p *plain) Many(vs ...int) int { p.v += len(vs); return p.v }

func (p *plain) value(v int) func(int)   { f := (*p).Set; f(v); return f }
func (p *plain) valueGet() func() int    { return (*p).Get }
func (p *plain) valueKeep(v int)         { f := (*p).Keep; f(v) }
func (p *plain) paren(v int)             { ((*p).Keep)(v) }
func (p *plain) parens(v int)            { ((*(p)).Keep)(v) }
func (p *plain) keep(v int)              { (*p).Keep(v) }
func (p *plain) add(v int) *plain        { return (*p).Add(v) }
func (p *plain) addPlain(v int) *plain   { return p.Add(v) }
func (p *plain) set(v int)               { (*p).Set(v) }
func (p *plain) chain(v int) *plain      { return (*p).Add(v).Add(v) }
func (p *plain) promoted(v int)          { f := (*p).SetW; f(v) }
func (p *plain) promotedCall(v int)      { (*p).SetW(v) }
func (p *plain) promotedGet() func() int { return (*p).GetW }
func (p *plain) field(v int)             { f := (*p).in.SetW; f(v) }
func (p *plain) atomicCall() int32       { return (*p).n.Add(1) }
func (p *plain) atomicValue() int32      { f := (*p).n.Add; return f(2) }
func (p *plain) passed(v int)            { apply((*p).Set, v) }
func (p *plain) deferred(v int)          { defer (*p).Set(v); defer (*p).Keep(v + 1) }
func (p *plain) spawned(v int) {
	done := make(chan bool)
	go func() { (*p).Set(v); done <- true }()
	<-done
}
func (p *plain) expr(v int)      { f := (*plain).Set; f(p, v) }
func (p *plain) variadic() int   { f := (*p).Many; return f(1, 2, 3) }
func (p *plain) only() (x plain) { x = *p; (*p).v = 7; return }
func (p *plain) addr(v int)      { f := (&(*p)).Set; f(v) }
func (p *plain) shadow(v int) {
	{
		p := &plain{}
		f := (*p).Set
		f(99)
	}
	(*p).v = v
}
func (p *plain) twice(q *plain) func(int) { f := (*q).Set; g := (*p).Set; f(1); return g }

func (p *plain) goKeep(v int, done chan bool) { go (*p).Signal(v, done) }
func (p *plain) Signal(v int, done chan bool) { p.v = v; kept = p; done <- true }

type list []int

func (l *list) Push(v int)      { *l = append(*l, v) }
func (l *list) pushTwice(v int) { f := (*l).Push; f(v); f(v) }
func (l list) Len() int         { return len(l) }
func (l *list) length() int     { f := (*l).Len; *l = nil; return f() }

type num int

func (n *num) Inc()      { *n++ }
func (n *num) incTwice() { f := (*n).Inc; f(); f() }

type box[T any] struct{ v T }

func (b *box[T]) Set(v T)           { b.v = v }
func (b *box[T]) viaDeref() func(T) { return (*b).Set }

func apply(f func(int), v int) { f(v) }

func main() {
	p := &plain{}
	p.value(1)(2)
	fmt.Println(p.v)
	g := p.valueGet()
	p.v = 3
	fmt.Println(g(), p.v)
	p.valueKeep(4)
	fmt.Println(p.v, kept == p)
	kept = nil
	p.paren(5)
	fmt.Println(p.v, kept == p)
	kept = nil
	p.parens(6)
	fmt.Println(p.v, kept == p)
	kept = nil
	p.keep(7)
	fmt.Println(p.v, kept == p)
	fmt.Println(p.add(1) == p, p.addPlain(1) == p, p.chain(1) == p, p.v)
	p.set(8)
	p.promoted(9)
	fmt.Println(p.v, p.w)
	p.promotedCall(10)
	h := p.promotedGet()
	p.w = 0
	fmt.Println(h(), p.w)
	p.field(11)
	fmt.Println(p.in.w, p.atomicCall(), p.atomicValue(), p.n.Load())
	p.passed(12)
	fmt.Println(p.v)
	p.deferred(13)
	fmt.Println(p.v)
	p.spawned(14)
	fmt.Println(p.v)
	p.expr(15)
	fmt.Println(p.v, p.variadic())
	p.addr(16)
	fmt.Println(p.v)
	p.shadow(17)
	fmt.Println(p.v)
	q := &plain{}
	p.twice(q)(18)
	fmt.Println(p.v, q.v)
	x := p.only()
	fmt.Println(x.v, p.v)
	done := make(chan bool)
	kept = nil
	p.goKeep(19, done)
	<-done
	fmt.Println(p.v, kept == p)
	var l list
	l.pushTwice(1)
	fmt.Println(l, l.length(), l == nil)
	var n num
	n.incTwice()
	fmt.Println(n)
	b := box[string]{}
	b.viaDeref()("b")
	fmt.Println(b.v)
	var z plain
	z.value(20)
	z.keep(21)
	fmt.Println(z.v, kept == &z)
	func() {
		defer func() { fmt.Println("recovered", recover()) }()
		var np *plain
		np.value(1)
	}()
}
