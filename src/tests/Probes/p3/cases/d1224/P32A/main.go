package main

import "fmt"

// Methods named with C# keywords, promoted from embedded interfaces.
type gate interface {
	Name() string
	sealed(n int) string
	lock() string
	params(xs ...int) int
	object() any
	is(o gate) bool
	base() *int
	event(f func(int) int) int
	plain() string
}
type part interface {
	sealed(n int) string
	plain() string
}
type onlyLock interface{ lock() string }
type onlyNew interface{ new() string }

type door struct {
	name string
	n    int
}

func (d door) Name() string              { return d.name }
func (d door) sealed(n int) string       { return fmt.Sprint(d.name, ".sealed.", n) }
func (d door) lock() string              { return d.name + ".lock" }
func (d door) params(xs ...int) int      { return len(xs) + d.n }
func (d door) object() any               { return d.n }
func (d door) is(o gate) bool            { return o != nil && o.Name() == d.name }
func (d door) base() *int                { v := d.n; return &v }
func (d door) event(f func(int) int) int { return f(d.n) }
func (d door) plain() string             { return d.name + ".plain" }
func (d door) new() string               { return d.name + ".new" }

type turn struct{ count int }

func (t *turn) Name() string              { return "turn" }
func (t *turn) sealed(n int) string       { t.count += n; return fmt.Sprint("turn.sealed.", t.count) }
func (t *turn) lock() string              { t.count++; return fmt.Sprint("turn.lock.", t.count) }
func (t *turn) params(xs ...int) int      { t.count += len(xs); return t.count }
func (t *turn) object() any               { return t }
func (t *turn) is(o gate) bool            { return o == gate(t) }
func (t *turn) base() *int                { return &t.count }
func (t *turn) event(f func(int) int) int { t.count = f(t.count); return t.count }
func (t *turn) plain() string             { return fmt.Sprint("turn.plain.", t.count) }
func (t *turn) new() string               { return "turn.new" }

// 1: one embedded interface, values and pointers.
type holds struct{ gate }
type over holds
type twice struct{ holds }
type viaPtr struct{ *holds }
type gen[T any] struct {
	gate
	v T
}
type genOver gen[int]

// 2: the struct's own method of the same name, by value and by pointer.
type ownValue struct{ gate }

func (ownValue) sealed(n int) string { return "ownValue.sealed" }
func (ownValue) lock() string        { return "ownValue.lock" }

type ownPointer struct {
	gate
	hits int
}

func (o *ownPointer) sealed(n int) string { o.hits++; return fmt.Sprint("ownPointer.sealed.", o.hits) }
func (o *ownPointer) lock() string        { o.hits++; return fmt.Sprint("ownPointer.lock.", o.hits) }

// 3: the nearer one wins: an embedded struct's own method beside a deeper interface, and the reverse.
type shallow struct{}

func (shallow) sealed(n int) string { return "shallow.sealed" }
func (shallow) plain() string       { return "shallow.plain" }

type nearStruct struct {
	shallow
	twice
}
type lower struct{ shallow }
type nearIface struct {
	part
	lower2
}
type lower2 struct{ lower }

// 4: two interfaces, each with its own.
type two struct {
	onlyLock
	onlyNew
}
type lockNew interface {
	lock() string
	new() string
}
type three struct {
	two
	n int
}

func all(g gate) string {
	p := g.base()
	*p += 100
	return fmt.Sprint(g.Name(), " ", g.sealed(1), " ", g.lock(), " ", g.params(1, 2), " ", g.params(), " ", g.object() != nil, " ", g.is(g), " ", *g.base(), " ", g.event(func(i int) int { return i + 1 }), " ", g.plain())
}

func some(p part) string { return p.sealed(2) + " " + p.plain() }

func main() {
	d := door{"d", 1}
	h := holds{d}
	ht := holds{&turn{}}
	fmt.Println("1a", all(h))
	fmt.Println("1b", all(&h))
	fmt.Println("1c", all(ht))
	fmt.Println("1d", all(&ht), ht.gate.(*turn).count)
	fmt.Println("1e", all(over(h)), all(&twice{ht}), all(twice{h}))
	fmt.Println("1f", all(viaPtr{&h}), all(&viaPtr{&ht}))
	g := gen[string]{d, "s"}
	gt := gen[int]{&turn{5}, 1}
	fmt.Println("1g", all(g), all(&g), all(gt), all(&gt), all(genOver(gt)))

	ov := ownValue{d}
	op := ownPointer{gate: d}
	fmt.Println("2a", all(ov), all(&ov))
	r1 := all(&op)
	h1 := op.hits
	r2 := some(&op)
	fmt.Println("2b", r1, h1, r2, op.hits)
	var asPart part = ov
	sealed := asPart.sealed
	lock := gate(&op).lock
	r3 := lock()
	h2 := op.hits
	fmt.Println("2c", sealed(1), r3, h2, gate.sealed(ov, 3), part.sealed(&op, 3))

	ns := nearStruct{shallow{}, twice{h}}
	ni := nearIface{d, lower2{}}
	fmt.Println("3a", some(ns), some(&ns), ns.sealed(1), ns.twice.sealed(1))
	fmt.Println("3b", some(ni), some(&ni), ni.sealed(1), ni.lower2.sealed(1))

	tw := two{d, &turn{}}
	th := &three{tw, 1}
	var ln lockNew = tw
	fmt.Println("4a", ln.lock(), ln.new(), lockNew(&tw).lock(), lockNew(th).new(), lockNew(*th).lock())
	if ol, ok := any(th).(onlyLock); ok {
		f := ol.lock
		fmt.Println("4b", f(), onlyNew(th).new())
	}
	vals := []gate{h, &h, ov, &op, g, &gt}
	total := 0
	for _, v := range vals {
		total += v.params(1, 2, 3) + len(v.sealed(0))
		if o, ok := v.(interface{ lock() string }); ok {
			total += len(o.lock())
		}
	}
	fmt.Println("5", total, op.hits)
}
