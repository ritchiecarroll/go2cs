// AddressOfFieldOffExplicitDeref: a field selected off an explicit dereference, `&(*x).f`, on an address
// operand's path is Go's implicit `&x.f`. Before the fix only the one-field form through a parameter or a
// local converted: a pointer receiver's `&(*r).c` failed to compile, a parenthesized `*(r)` and an element
// `&(*q).a[0]` too, and `&(*q).in.x` compiled to a box over a copy, so the write was lost.
package main

import "fmt"

type C struct{ n int }

func (c *C) Inc() { c.n++ }

type In struct{ x C }

type St struct {
	c  C
	a  [2]C
	in In
}

// A pointer receiver.
func (r *St) rStar()       { p := &(*r).c; p.Inc() }
func (r *St) rStarParen()  { p := &(*(r)).c; p.Inc() }
func (r *St) rStarNested() { p := &(*r).in.x; p.Inc() }
func (r *St) rStarElem()   { p := &(*(r)).a[1]; p.Inc() }
func (r *St) rStarElemN()  { p := &(*r).a[1].n; *p += 10 }

// A pointer parameter.
func qStar(q *St)       { p := &(*q).c; p.Inc() }
func qStarParen(q *St)  { p := &(*(q)).c; p.Inc() }
func qStarNested(q *St) { p := &(*q).in.x; p.Inc() }
func qStarElem(q *St)   { p := &(*q).a[0]; p.Inc() }

// A pointer field, a package variable, a named pointer type and a generic receiver.
type Holder struct{ p *St }

func viaField(o Holder) { p := &(*o.p).in.x; p.Inc() }

var g = &St{}

func viaGlobal() { p := &(*g).in.x; p.Inc() }

type PS *St

func viaNamed(q PS) { p := &(*q).c; p.Inc() }

type G[T any] struct {
	v  T
	in In
}

func (r *G[T]) gStar() { p := &(*r).in.x; p.Inc() }

// A double pointer keeps its dereference: `(*pp).c` is not `pp.c`.
func ptrptr(pp **St) { p := &(*pp).c; p.Inc() }

// A struct with a field named Value: the explicit form's general dereference, `(r).Value`, named that field
// and compiled to a box over a copy of it, so both writes were lost (P3's probe pk).
type V struct{ c C }

type TV struct {
	Value V
	c     C
}

func (r *TV) tvStar()  { p := &(*(r)).c; p.Inc() }
func (r *TV) tvValue() { p := &(*r).Value.c; p.Inc() }

// A named pointer type two fields deep, implicit and explicit: its chain was not routed through the wrapper,
// so the address boxed a copy of `q.in` and the call ran on one.
func namedDeep(q PS)     { p := &q.in.x; p.Inc() }
func namedStarDeep(q PS) { p := &(*q).in.x; p.Inc() }
func namedCall(q PS)     { q.in.x.Inc() }

// A named pointer's element address: the wrapper did not declare the box's field-element `at`, so
// `&q.a[1]` was CS1501.
func namedElem(q PS)     { p := &q.a[1]; p.Inc() }
func namedStarElem(q PS) { p := &(*q).a[0]; p.Inc() }

// A base that is not a variable named by identifiers: a field reached through another dereference, a dereferenced
// double pointer, a call (as an address and as an argument), an index, an element off a call, a dereferenced
// address, and an explicit address, `(&s).in.x`. Each boxed a copy, so the write was lost.
var cs = &St{}

func cur() *St { return cs }

func bump(c *C) { c.n += 10 }

func viaDerefField(o *Holder) { p := &(*(*o).p).in.x; p.Inc() }
func viaPtrPtr(pp **St)       { p := &(**pp).in.x; p.Inc() }
func viaCall()                { p := &(*cur()).in.x; p.Inc(); bump(&(*cur()).in.x) }
func viaIndex(ps []*St)       { p := &(*ps[0]).in.x; p.Inc() }
func viaCallElem()            { p := &(*cur()).a[0]; p.Inc() }
func viaAddr() int            { s := St{}; p := &(*&s).in.x; p.Inc(); return s.in.x.n }
func viaAddrParen() int       { s := St{}; p := &(&s).in.x; p.Inc(); return s.in.x.n }

// A base holding a function literal: a literal called (as an address and as an argument), one passed as an argument,
// one in an index, one whose parameter shadows the enclosing one, and an element off a literal's call. The rewrite
// declined such a base, so each boxed a copy and the write was lost (the review of 8894c5d336).
func id(q *St, f func() int) *St { _ = f(); return q }

func flCall(t *St) int {
	p := &(*func() *St { return t }()).in.x
	p.Inc()
	bump(&(*func() *St { return t }()).in.x)
	return t.in.x.n
}

func flArg(t *St) int      { p := &(*id(t, func() int { return 1 })).in.x; p.Inc(); return t.in.x.n }
func flIndex(ts []*St) int { p := &(*ts[func() int { return 0 }()]).in.x; p.Inc(); return ts[0].in.x.n }
func flElem(t *St) int     { p := &(*func() *St { return t }()).a[1]; p.Inc(); return t.a[1].n }

// The literal's parameter shadows the package variable it is called with.
var gsh = &St{}

func flShadow() int { p := &(*func(gsh *St) *St { return gsh }(gsh)).in.x; p.Inc(); return gsh.in.x.n }

// An immediately invoked literal given the enclosing function's deref-aliased pointer parameter, or the method's
// direct-ж receiver, receives the box: the argument rendered the value alias, which cannot bind the literal's
// pointer parameter (CS1503).
func flParam(s *St) int     { p := &(*func(s *St) *St { return s }(s)).in.x; p.Inc(); return s.in.x.n }
func iifeArg(s *St) int     { func(q *St) { q.in.x.Inc() }(s); p := &s.in.x; p.Inc(); return s.in.x.n }
func (r *St) iifeRecv() int { p := &r.c; func(q *St) { q.c.Inc() }(r); p.Inc(); return r.c.n }

// The same arguments, given to a literal's interface parameter, cross as the pointer: the value alias put the
// struct VALUE in the interface, so the assertion back to the pointer failed with no error. Beside them, the other
// marks the ordinary interface arm carries: an untyped constant boxes as Go's int, and a nil pointer stays non-nil.
type Sv struct{ n int }

func (s *Sv) String() string { return fmt.Sprint("Sv", s.n) }

func iifeAny(p *Sv) bool {
	p.n++
	return func(x any) bool { q, ok := x.(*Sv); return ok && q == p }(p)
}

func iifeStringer(p *Sv) string { p.n++; return func(x fmt.Stringer) string { return x.String() }(p) }

func (r *Sv) iifeRecvAny() bool {
	q := &r.n
	*q++
	return func(x any) bool { s, ok := x.(*Sv); return ok && s == r }(r)
}

func iifeConst() string { return func(x any) string { return fmt.Sprintf("%T", x) }(5) }

func iifeNilPtr() bool { var p *Sv; return func(x any) bool { return x != nil }(p) }

func main() {
	s := &St{}
	s.rStar()
	s.rStarParen()
	s.rStarNested()
	s.rStarElem()
	s.rStarElemN()
	fmt.Println("receiver", s.c.n, s.in.x.n, s.a[1].n)

	t := &St{}
	qStar(t)
	qStarParen(t)
	qStarNested(t)
	qStarElem(t)
	fmt.Println("parameter", t.c.n, t.in.x.n, t.a[0].n)

	l := &St{}
	lp := &(*l).in.x
	lp.Inc()
	le := &(*(l)).a[1]
	le.Inc()
	fmt.Println("local", l.in.x.n, l.a[1].n)

	h := Holder{p: &St{}}
	viaField(h)
	viaGlobal()
	n := &St{}
	viaNamed(n)
	gr := &G[string]{v: "g"}
	gr.gStar()
	fmt.Println("field", h.p.in.x.n, "global", g.in.x.n, "named", n.c.n, "generic", gr.in.x.n)

	ptrptr(&s)
	fmt.Println("double pointer", s.c.n)

	tv := &TV{}
	tv.tvStar()
	tv.tvValue()
	fmt.Println("field named Value", tv.c.n, tv.Value.c.n)

	nd := &St{}
	namedDeep(nd)
	namedStarDeep(nd)
	namedCall(nd)
	var nl PS = &St{}
	nlp := &nl.in.x
	nlp.Inc()
	fmt.Println("named pointer chain", nd.in.x.n, nl.in.x.n)

	ne := &St{}
	namedElem(ne)
	namedStarElem(ne)
	fmt.Println("named pointer element", ne.a[0].n, ne.a[1].n)

	ho := &Holder{p: &St{}}
	viaDerefField(ho)
	pps := &St{}
	viaPtrPtr(&pps)
	viaCall()
	ps := []*St{{}}
	viaIndex(ps)
	viaCallElem()
	fmt.Println("other bases", ho.p.in.x.n, pps.in.x.n, cs.in.x.n, ps[0].in.x.n, cs.a[0].n, viaAddr(), viaAddrParen())

	fmt.Println("function literal bases", flCall(&St{}), flArg(&St{}), flIndex([]*St{{}}), flShadow(), flElem(&St{}))
	fmt.Println("pointer parameter argument", flParam(&St{}), iifeArg(&St{}), (&St{}).iifeRecv())
	fmt.Println("interface parameter argument", iifeAny(&Sv{}), iifeStringer(&Sv{}), (&Sv{}).iifeRecvAny(), iifeConst(), iifeNilPtr())
}
