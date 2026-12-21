// A deferred or spawned call of a POINTER-receiver method promoted through an embedded POINTER binds that
// pointer when the statement runs, as a method value does.
package main

import (
	"fmt"

	"PromotedPointerEmbedDeferGo/lib"
)

type point struct{ x, y int }

func (p *point) Move(d int) { p.x += d }

func (p *point) Later(c chan<- int) { c <- p.x * 10 }

func (p *point) Reset() { p.x = 0 }

func (p *point) Get() int { return p.x }

// Show and Ping return a result, so no nullary or go-statement method group takes them: the call is a thunk.
func (p *point) Show() int {
	fmt.Println("show", p.x)
	return p.x
}

func (p *point) Ping(c chan<- int) int {
	c <- p.x
	return p.x
}

// Report has an argument and no result: a method group with its argument, not a thunk.
func (p *point) Report(n int) { fmt.Println("void", n, p.x) }

type outer struct{ *point }

type deep struct{ outer }

type mixed struct {
	name string
	*point
}

type counted struct{ *lib.Counter }

// A value embed after the pointer: Move is called on the point inside midv, not on a pointer embed.
type midv struct{ point }

type ptrThenValue struct{ *midv }

// An embedded field named as its own type is renamed in C#; so is the field that reaches it.
type Counter struct{ *lib.Counter }

type wrap2 struct{ *Counter }

// A defined type over outer keeps outer's fields, so a.Move is promoted through a.point.
type alt outer

// Tally is promoted through lib's unexported embed link, which the walk names past.
type chained struct{ *lib.Chain }

// Two pointer embeds: a copy of twoPtr shares the *outer that holds the point.
type twoPtr struct{ *outer }

// Two pointer embeds and then a value: Show is called on the point inside the second pointer's midv.
type twoPtrValue struct{ *ptrThenValue }

// Pointer, value, pointer, value: the second pointer is reached through a value embed.
type valueBelow struct{ ptrThenValue }

type pvpv struct{ *valueBelow }

// Past lib's unexported value hop rim, through the exported pointer embed Frame Go promotes past it: two pointer embeds,
// and one.
type panelHolder struct{ *lib.Panel }

type panelValue struct{ lib.Panel }

func moved(o outer) int {
	defer o.Move(7)
	return o.x
}

func reset(o outer) {
	defer o.Reset()
	o.Move(1)
}

func deepMoved(d deep) {
	defer d.Move(3)
}

func ptrOuter(op *outer) {
	defer op.Move(2)
}

func got(o outer) (n int) {
	defer func() { n += o.Get() }()
	defer o.Move(5)
	return 0
}

// The embedded pointer is read at the defer statement: the later reassignment does not move the deferred call.
func rebound(o outer, other *point) {
	defer o.Move(1000)
	o.point = other
	o.Move(1)
}

func foreign(c counted) {
	defer c.Add(9)
	c.Add(1)
}

func valueAfterPointer(v ptrThenValue) {
	defer v.Move(4)
	v.x = 50
}

func renamed(c Counter) {
	defer c.Add(10)
	c.Counter = &lib.Counter{N: 900}
}

func renamedDeep(w wrap2) {
	defer w.Add(1)
}

// Before the cure this deferred call read a.point when it ran, and moved the new point.
func reboundAlt(a *alt) {
	defer a.Move(7)
	a.point = &point{100, 0}
}

func chain(c chained) {
	defer c.Plus(3)
	c.Swap()
}

// A method with a result binds the embedded pointer at the statement too, through a pointer outer, an element and a
// second pointer embed; before, its thunk read the embed when it ran and showed the new point.
func resultViaPointer(op *outer, other *point) {
	defer op.Show()
	op.point = other
}

func resultViaElement(os []outer, other *point) {
	defer os[0].Show()
	os[0].point = other
}

func resultViaTwoPointers(t twoPtr, other *point) {
	defer t.Show()
	t.outer.point = other
}

func spawnedResult(op *outer, other *point, c chan int) {
	go op.Ping(c)
	op.point = other
}

// A method declared on a VALUE embed below a pointer embed is called on that value's address, which Go takes at the
// statement through the pointer: a later write of the pointer embed does not move the call, while a write through it
// to the value is seen, since the address is the same.
func valueEmbedViaPointer(op *ptrThenValue, other *midv) {
	defer op.Show()
	op.midv = other
}

func valueEmbedViaElement(vs []ptrThenValue, other *midv) {
	defer vs[0].Show()
	vs[0].midv = other
}

func valueEmbedWrittenThrough(v ptrThenValue) {
	defer v.Show()
	v.midv.point = point{9, 0}
}

func spawnedValueEmbed(op *ptrThenValue, other *midv, c chan int) {
	go op.Ping(c)
	op.midv = other
}

// Go evaluates the FINAL receiver at the statement, past the LAST pointer on the path: a later write of any pointer on
// it, the second of two, or the receiver variable itself, does not move the deferred call or the method value.
func twoPointersThenValue(t twoPtrValue, other *midv) {
	defer t.Show()
	t.ptrThenValue.midv = other
}

func pointerValuePointerValue(p pvpv, other *midv) {
	defer p.Show()
	p.valueBelow.ptrThenValue.midv = other
}

func twoPointersThenValueVoid(t twoPtrValue, other *midv) {
	defer t.Report(77)
	t.ptrThenValue.midv = other
}

func methodValueViaPointer(op *outer, other *point) {
	f := op.Get
	op.point = other
	fmt.Println("value", f())
}

func methodValueBelowPointer(vp *ptrThenValue, other *midv) {
	f := vp.Get
	vp.midv = other
	fmt.Println("value", f())
}

func methodValueReassignedParameter(p *point, other *point) {
	f := p.Get
	p = other
	fmt.Println("value", f(), p.x)
}

func reassignedParameter(p *point, other *point) {
	defer p.Show()
	p = other
	_ = p
}

func reassignedPromotedParameter(op *outer, other *outer) {
	defer op.Show()
	op = other
	_ = op
}

// Only the receiver variable is a pointer, and a value embed holds the method below it.
func reassignedValueTailParameter(p *midv, other *midv) {
	defer p.Show()
	p = other
	_ = p
}

// A method value of a VALUE receiver variable binds past its pointer embed too.
func methodValueOfValue(o outer, other *point) {
	f := o.Get
	o.point = other
	fmt.Println("value", f())
}

func methodValueOfValueBelowPointer(t ptrThenValue, other *midv) {
	f := t.Get
	t.midv = other
	fmt.Println("value", f())
}

// The same binding past another package's unexported value hop, named through the pointer Go promotes past it.
func foreignTwoPointers(ph panelHolder) {
	defer ph.Say()
	ph.Reframe(2)
}

func foreignOnePointer(pv panelValue) {
	defer pv.Say()
	pv.Reframe(2)
}

func foreignMethodValue(ph panelHolder) {
	f := ph.Say
	ph.Reframe(2)
	f()
}

// A range clause assigns the parameter too: Go calls Show and Get on the first p.
func rangeReassignedParameter(p *point, ps []*point) {
	defer p.Show()
	f := p.Get
	for _, p = range ps {
	}
	fmt.Println("range", f(), p.x)
}

type shower interface{ Show() int }

func rangeReassignedInterface(s shower, ss []shower) {
	defer s.Show()
	for _, s = range ss {
	}
}

// Say is nil-safe, so a call on a nil *point prints; its result makes a deferred call a thunk.
func (p *point) Say() int {
	if p == nil {
		fmt.Println("say nil")
		return 0
	}
	fmt.Println("say", p.x)
	return p.x
}

// A return with operands assigns the named result before the deferred calls run: Go binds the nil r at the defer.
func namedResultReturned(b *point) (r *point) {
	defer r.Say()
	f := r.Say
	defer f()
	return b
}

type sayer interface{ Say() int }

// On a nil interface result Go faults at the defer statement itself, before the return assigns it.
func namedInterfaceResult(b *point) (s sayer) {
	defer func() { fmt.Println("recovered", recover() != nil) }()
	defer s.Say()
	return b
}

// A nil embedded pointer faults when the deferred call runs, after the statements past the defer; a nil outer
// faults at the defer statement itself, when Go reads the embed.
func nilEmbedded() {
	defer func() { fmt.Println("recovered", recover() != nil) }()
	o := outer{}
	defer o.Show()
	fmt.Println("past the defer")
}

func nilOuter() {
	defer func() { fmt.Println("recovered", recover() != nil) }()
	var op *outer
	defer op.Show()
	fmt.Println("past the defer")
}

func main() {
	o := outer{&point{5, 0}}
	moved(o)
	c := make(chan int)
	go o.Later(c)
	fmt.Println(o.x, <-c)
	reset(o)
	fmt.Println(o.x)
	d := deep{outer{&point{1, 0}}}
	deepMoved(d)
	go d.Later(c)
	fmt.Println(d.x, <-c)
	ptrOuter(&o)
	fmt.Println(o.x, got(o))
	m := mixed{"m", &point{4, 0}}
	func() { defer m.Move(6) }()
	go m.Later(c)
	fmt.Println(m.name, m.x, <-c)
	other := &point{}
	rebound(o, other)
	fmt.Println(o.x, other.x)
	k := counted{&lib.Counter{N: 2}}
	foreign(k)
	go k.Report(c)
	fmt.Println(k.N, <-c)
	v := ptrThenValue{&midv{point{1, 0}}}
	valueAfterPointer(v)
	fmt.Println(v.x)
	rc := Counter{&lib.Counter{N: 1}}
	keepCounter := rc.Counter
	renamed(rc)
	fmt.Println(keepCounter.N, rc.N)
	w := wrap2{&Counter{&lib.Counter{N: 3}}}
	renamedDeep(w)
	fmt.Println(w.N)
	start := &point{5, 0}
	a := &alt{start}
	reboundAlt(a)
	fmt.Println(start.x, a.x)
	ch := chained{lib.NewChain(1)}
	oldTally := ch.Tally
	chain(ch)
	fmt.Println(oldTally.N, ch.N)
	resultViaPointer(&outer{&point{1, 0}}, &point{2, 0})
	resultViaElement([]outer{{&point{1, 0}}}, &point{2, 0})
	resultViaTwoPointers(twoPtr{&outer{&point{1, 0}}}, &point{2, 0})
	spawnedResult(&outer{&point{1, 0}}, &point{2, 0}, c)
	fmt.Println("ping", <-c)
	nilEmbedded()
	nilOuter()
	valueEmbedViaPointer(&ptrThenValue{&midv{point{1, 0}}}, &midv{point{2, 0}})
	valueEmbedViaElement([]ptrThenValue{{&midv{point{1, 0}}}}, &midv{point{2, 0}})
	valueEmbedWrittenThrough(ptrThenValue{&midv{point{1, 0}}})
	spawnedValueEmbed(&ptrThenValue{&midv{point{1, 0}}}, &midv{point{2, 0}}, c)
	fmt.Println("ping", <-c)
	twoPointersThenValue(twoPtrValue{&ptrThenValue{&midv{point{1, 0}}}}, &midv{point{2, 0}})
	pointerValuePointerValue(pvpv{&valueBelow{ptrThenValue{&midv{point{1, 0}}}}}, &midv{point{2, 0}})
	twoPointersThenValueVoid(twoPtrValue{&ptrThenValue{&midv{point{1, 0}}}}, &midv{point{2, 0}})
	methodValueViaPointer(&outer{&point{1, 0}}, &point{2, 0})
	methodValueBelowPointer(&ptrThenValue{&midv{point{1, 0}}}, &midv{point{2, 0}})
	methodValueReassignedParameter(&point{1, 0}, &point{2, 0})
	reassignedParameter(&point{1, 0}, &point{2, 0})
	reassignedPromotedParameter(&outer{&point{1, 0}}, &outer{&point{2, 0}})
	reassignedValueTailParameter(&midv{point{1, 0}}, &midv{point{2, 0}})
	methodValueOfValue(outer{&point{1, 0}}, &point{2, 0})
	methodValueOfValueBelowPointer(ptrThenValue{&midv{point{1, 0}}}, &midv{point{2, 0}})
	foreignTwoPointers(panelHolder{lib.NewPanel(1)})
	foreignOnePointer(panelValue{*lib.NewPanel(1)})
	foreignMethodValue(panelHolder{lib.NewPanel(1)})
	rangeReassignedParameter(&point{1, 0}, []*point{{2, 0}})
	rangeReassignedInterface(&point{1, 0}, []shower{&point{2, 0}})
	namedResultReturned(&point{2, 0})
	namedInterfaceResult(&point{2, 0})
}
