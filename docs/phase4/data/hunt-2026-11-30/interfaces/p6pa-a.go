package main

import (
	"fmt"
	"unsafe"
)

type P struct{ n int }

func (p *P) Show() string { return fmt.Sprint("P", p.n) }

// Receivers.
func (p *P) SelfEmpty() interface{} { return interface{}(p) }
func (p *P) SelfAny() any           { return any(p) }
func (p *P) SelfParen() any         { return interface{}((p)) }
func (p P) Copy() interface{}       { return interface{}(p) }

type PP *P
type Q P
type Shower interface{ Show() string }
type H struct {
	p *P
	m map[string]*P
}

func get(p *P) *P { return p }

// Operands that are not a bare parameter.
func field(h *H) interface{}        { return interface{}(h.p) }
func elem(h H) interface{}          { return interface{}(h.m["k"]) }
func call(p *P) interface{}         { return interface{}(get(p)) }
func addr() (interface{}, *P)       { x := P{1}; return interface{}(&x), &x }
func lit() interface{}              { return interface{}(&P{2}) }
func value(p *P) interface{}        { return interface{}(*p) }
func intPtr(i *int) interface{}     { return interface{}(i) }
func ptrPtr(pp **P) interface{}     { return interface{}(pp) }
func namedPtr(p PP) interface{}     { return interface{}(p) }
func iface(s Shower) interface{}    { return interface{}(s) }
func nilLit() interface{}           { return interface{}(nil) }
func slice(s []int) interface{}     { return interface{}(s) }
func fn(f func() int) interface{}   { return interface{}(f) }
func uptr(p *P) interface{}         { return interface{}(unsafe.Pointer(p)) }
func other(p *P) *Q                 { return (*Q)(p) }
func named(p *P) PP                 { return (PP)((p)) }
func namedLocal() (PP, *P)          { l := &P{8}; return PP(l), l }
func generic[T any](v T) interface{} { return interface{}(v) }
func genericPtr[T any](v *T) interface{} { return interface{}(v) }
func reassigned(v *P) interface{} {
	v = &P{70}
	return interface{}(v)
}
func closure(v *P) func() interface{} {
	return func() interface{} { return interface{}(v) }
}

type MyStr string

const cs MyStr = "named"

func main() {
	p := &P{3}
	fmt.Println(p.SelfEmpty().(*P) == p, p.SelfAny().(*P) == p, p.SelfParen().(*P) == p)
	c := p.Copy()
	p.n = 4
	fmt.Println(c.(P).n, p.n)

	h := &H{p: p, m: map[string]*P{"k": p}}
	fmt.Println(field(h).(*P) == p, elem(*h).(*P) == p, call(p).(*P) == p)
	a, x := addr()
	x.n = 11
	fmt.Println(a.(*P).n, lit().(*P).n)
	v := value(p)
	p.n = 5
	fmt.Println(v.(P).n)

	i := 6
	ip := intPtr(&i)
	i = 7
	fmt.Println(*ip.(*int))
	pp := &p
	fmt.Println(ptrPtr(pp).(**P) == pp, namedPtr(PP(p)).(PP) == PP(p))
	var s Shower = p
	fmt.Println(iface(s).(*P) == p, nilLit() == nil, iface(nil) == nil)
	sl := []int{1}
	fmt.Println(len(slice(sl).([]int)), fn(func() int { return 9 }).(func() int)())
	fmt.Println(uptr(p).(unsafe.Pointer) == unsafe.Pointer(p), other(p).n, (*P)(named(p)) == p)
	np, l := namedLocal()
	fmt.Println((*P)(np) == l)
	fmt.Println(generic(p).(*P) == p, generic(3).(int), genericPtr(p).(*P) == p)
	fmt.Println(reassigned(p).(*P).n, closure(p)().(*P) == p)

	var nilp *P
	fmt.Println(nilp.SelfEmpty() == nil, nilp.SelfEmpty().(*P) == nil, field(&H{}) == nil, field(&H{}).(*P) == nil)

	e1 := interface{}(true)
	e2 := interface{}("s")
	e3 := interface{}(1 + 2i)
	e4 := interface{}(cs)
	e5 := interface{}(int8(3))
	e6 := interface{}(1 << 3)
	_, b1 := e1.(bool)
	_, b2 := e2.(string)
	_, b3 := e3.(complex128)
	_, b4 := e4.(MyStr)
	_, b5 := e5.(int8)
	_, b6 := e6.(int)
	fmt.Println(b1, b2, b3, b4, b5, b6, e2 == any("s"), e4 == any(cs))
}
