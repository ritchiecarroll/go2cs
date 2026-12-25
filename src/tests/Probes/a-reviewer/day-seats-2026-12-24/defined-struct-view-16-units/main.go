// A struct viewed through unsafe.Pointer as a type defined over another struct of the same fields.
package main

import (
	"fmt"
	"unsafe"
)

type namer interface{ Name() string }
type label string

func (l label) Name() string { return string(l) }

type term struct {
	tilde bool
	typ   namer
	next  *term
}
type other struct {
	tilde bool
	typ   namer
	next  *term
}
type Other other
type Again Other
type held struct{ o Other }
type held2 struct{ h held }

func (o *Other) Flip()        { o.tilde = !o.tilde }
func (o Other) Label() string { return fmt.Sprint(o.tilde, o.typ, o.next != nil) }

type blank struct {
	_ int32
	p *int
	n int32
}
type blankTwin struct {
	_ int32
	p *int
	n int32
}
type Blank blankTwin

type zero struct {
	_ struct{}
	s string
	e [0]int
	p *int
}
type zeroTwin struct {
	_ struct{}
	s string
	e [0]int
	p *int
}
type Zero zeroTwin

type arr struct {
	a [3]int
	p *int
	b [2]string
}
type arrTwin struct {
	a [3]int
	p *int
	b [2]string
}
type Arr arrTwin

type arrOther struct {
	a [4]int
	p *int
	b [2]string
}
type ArrOther arrOther

type gen[T any] struct {
	v T
	p *T
	s []T
}
type genTwin[T any] struct {
	v T
	p *T
	s []T
}
type Gen[T any] genTwin[T]

type rich struct {
	s  string
	xs []int
	m  map[string]int
	i  any
	f  func() int
	c  chan int
	n  int64
}
type richTwin struct {
	s  string
	xs []int
	m  map[string]int
	i  any
	f  func() int
	c  chan int
	n  int64
}
type Rich richTwin

type inner struct{ p *int }
type inner2 struct{ p *int }
type nest struct {
	in inner
	n  int
}
type nestTwin struct {
	in inner2
	n  int
}
type Nest nestTwin

type flat struct{ x, y int32 }
type flatTwin struct{ x, y int32 }
type Flat flatTwin

type swapped struct {
	next  *term
	typ   namer
	tilde bool
}
type Swapped swapped

type fewer struct {
	tilde bool
	typ   namer
}
type Fewer fewer

type kinds struct {
	tilde bool
	typ   namer
	next  *int
}
type Kinds kinds

func show(n int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%04d PANIC %v\n", n, r)
		}
	}()
	fmt.Printf("%04d %s\n", n, f())
}

func u0001() string {
	t := &term{true, label("x"), &term{}}
	o := (*Other)(unsafe.Pointer(t))
	r := fmt.Sprint(o.tilde, o.typ, o.next == t.next)
	t.typ = label("y")
	t.tilde = false
	r += fmt.Sprint(o.typ, o.tilde)
	o.typ, o.next = label("z"), nil
	o.Flip()
	return r + fmt.Sprint(t.typ, t.next == nil, t.tilde, o.Label())
}

func u0002() string {
	t := &term{true, label("x"), nil}
	o := (*Other)(unsafe.Pointer(t))
	c := *o
	c.typ = label("copy")
	*o = Other{typ: label("whole"), next: t}
	back := (*term)(unsafe.Pointer(o))
	back.tilde = true
	return fmt.Sprint(t.typ, c.typ, t.tilde, o.tilde, t.next == t, back == t, unsafe.Pointer(o) == unsafe.Pointer(t), c.tilde)
}

func u0003() string {
	t := &term{true, label("x"), nil}
	a := (*Again)(unsafe.Pointer(t))
	h := (*held)(unsafe.Pointer(t))
	h2 := (*held2)(unsafe.Pointer(t))
	a.typ = label("again")
	r := fmt.Sprint(t.typ, h.o.typ, h2.h.o.typ)
	h2.h.o.typ = label("deep")
	h.o.tilde = false
	return r + fmt.Sprint(t.typ, a.typ, t.tilde, a.tilde)
}

func u0004() string {
	x, y := 1, 2
	b := &blank{p: &x, n: 3}
	v := (*Blank)(unsafe.Pointer(b))
	r := fmt.Sprint(*v.p, v.n)
	v.p, v.n = &y, 4
	b.n++
	return r + fmt.Sprint(*b.p, b.n, v.n, unsafe.Sizeof(*v))
}

func u0005() string {
	x, y := 1, 2
	z := &zero{s: "s", p: &x}
	v := (*Zero)(unsafe.Pointer(z))
	r := fmt.Sprint(v.s, *v.p, len(v.e))
	v.s, v.p = "t", &y
	z.s += "u"
	return r + fmt.Sprint(z.s, *z.p, v.s)
}

func u0006() string {
	x := 7
	a := &arr{a: [3]int{1, 2, 3}, p: &x, b: [2]string{"a", "b"}}
	v := (*Arr)(unsafe.Pointer(a))
	r := fmt.Sprint(v.a, *v.p, v.b)
	v.a[1] = 20
	v.b[0] = "A"
	a.a[2] = 30
	a.b[1] = "B"
	whole := v.a
	whole[0] = 99
	return r + fmt.Sprint(a.a, a.b, v.a, v.b, whole[0])
}

func u0007() string {
	x := 5
	g := &gen[int]{v: 1, p: &x, s: []int{1}}
	v := (*Gen[int])(unsafe.Pointer(g))
	v.v = 2
	v.s = append(v.s, 2)
	g.p = &v.v
	gs := &gen[string]{v: "a"}
	vs := (*Gen[string])(unsafe.Pointer(gs))
	vs.v += "b"
	gs.s = []string{"x"}
	return fmt.Sprint(g.v, g.s, *v.p, gs.v, vs.s)
}

func u0008() string {
	r := &rich{s: "s", xs: []int{1}, m: map[string]int{"a": 1}, i: 3, f: func() int { return 4 }, c: make(chan int, 1), n: 5}
	v := (*Rich)(unsafe.Pointer(r))
	v.s, v.n, v.i = "t", 6, "i"
	v.xs = append(v.xs, 2)
	v.m["b"] = 2
	v.c <- 9
	r.f = func() int { return 40 }
	return fmt.Sprint(r.s, r.n, r.i, r.xs, len(r.m), <-r.c, v.f(), v.m["a"])
}

func u0009() string {
	x, y := 1, 2
	n := &nest{in: inner{&x}, n: 3}
	v := (*Nest)(unsafe.Pointer(n))
	v.in.p = &y
	v.n = 4
	return fmt.Sprint(*n.in.p, n.n, *v.in.p)
}

func u0010() string {
	f := &flat{1, 2}
	v := (*Flat)(unsafe.Pointer(f))
	v.x = 10
	f.y = 20
	return fmt.Sprint(*f, *v)
}

func u0011() string {
	terms := []term{{typ: label("a")}, {typ: label("b"), tilde: true}}
	o := (*Other)(unsafe.Pointer(&terms[1]))
	o.typ = label("B")
	arrT := [2]term{{typ: label("c")}, {typ: label("d")}}
	oa := (*Other)(unsafe.Pointer(&arrT[0]))
	oa.tilde = true
	st := struct {
		n int
		t term
	}{1, term{typ: label("e")}}
	os := (*Other)(unsafe.Pointer(&st.t))
	os.typ = label("E")
	m := map[string]*term{"k": {typ: label("m")}}
	(*Other)(unsafe.Pointer(m["k"])).tilde = true
	return fmt.Sprint(terms[1].typ, o.tilde, arrT[0].tilde, st.t.typ, st.n, m["k"].tilde)
}

func u0012() string {
	var t *term
	o := (*Other)(unsafe.Pointer(t))
	t2 := &term{typ: label("q")}
	var u unsafe.Pointer = unsafe.Pointer(t2)
	o2 := (*Other)(u)
	o3 := (*Other)(unsafe.Pointer((*Again)(u)))
	o3.tilde = true
	return fmt.Sprint(o == nil, o2.typ, t2.tilde, o2 == o3)
}

func u0013() string {
	t := &term{true, label("x"), &term{}}
	v := (*Swapped)(unsafe.Pointer(t))
	return fmt.Sprint("made ", v != nil, " read ", v.next != nil)
}

func u0014() string {
	t := &term{true, label("x"), &term{}}
	v := (*Fewer)(unsafe.Pointer(t))
	return fmt.Sprint("made ", v != nil, " read ", v.tilde, v.typ)
}

func u0015() string {
	t := &term{true, label("x"), nil}
	v := (*Kinds)(unsafe.Pointer(t))
	return fmt.Sprint("made ", v != nil, " read ", v.tilde, v.next == nil)
}

func u0016() string {
	x := 7
	a := &arr{a: [3]int{1, 2, 3}, p: &x}
	v := (*ArrOther)(unsafe.Pointer(a))
	return fmt.Sprint("made ", v != nil, " read ", v.a[0])
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(9, u0009)
	show(10, u0010)
	show(11, u0011)
	show(12, u0012)
	show(13, u0013)
	show(14, u0014)
	show(15, u0015)
	show(16, u0016)
}
