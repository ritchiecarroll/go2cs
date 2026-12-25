package main

import (
	"fmt"
	"reflect"
	"strings"
)

type A struct{ x int }

func (a A) Name() string   { return fmt.Sprint("A", a.x) }
func (a *A) Set(i int)     { a.x = i }

type B struct {
	A
	x string
}
type C struct {
	*B
	A2
}
type A2 struct{ y int }

func (a A2) Y() int { return a.y }

type D struct {
	C
	strings.Builder
}
type I interface{ Name() string }
type EI struct {
	I
	n int
}
type Over struct{ A }

func (o Over) Name() string { return "over-" + o.A.Name() }

type Pair[T comparable] struct{ a, b T }
type U struct {
	i any
	s string
	c complex128
	f [2]float32
	p *int
	h chan int
	n struct{ z any }
}
type Rec struct {
	Name string `json:"n"`
	Sub  struct{ V []int }
}
type M1 struct{ a, b int }
type M2 struct{ a, b int }
type M3 M1

func main() {
	b := B{A{1}, "bx"}
	fmt.Println("01", b.x, b.A.x, b.Name())
	b.Set(2)
	c := C{&b, A2{3}}
	c.Set(4)
	fmt.Println("02", b.A.x, c.Name(), c.Y(), c.x)
	d := D{C: c}
	d.WriteString("hi")
	d.B.x = "changed"
	fmt.Println("03", d.String(), d.Len(), d.C.x, b.x)
	e := EI{I: b, n: 1}
	b.Set(5)
	fmt.Println("04", e.Name(), e.I.(B).A.x, e == EI{I: B{A{4}, "changed"}, n: 1})
	e.I = &b
	b.Set(6)
	fmt.Println("05", e.Name(), e == EI{I: &b, n: 1}, e == EI{I: b, n: 1})
	o := Over{A{7}}
	var i I = o
	fmt.Println("06", o.Name(), i.Name(), o.A.Name(), EI{I: o}.Name())
	i = &o
	o.x = 8
	fmt.Println("07", i.Name())
	n := 1
	ch := make(chan int)
	u := U{i: 1, s: "a", c: 1 + 2i, f: [2]float32{1, 2}, p: &n, h: ch}
	v := u
	fmt.Println("08", u == v)
	v.n.z = u.i
	fmt.Println("09", u == v)
	u.n.z = 1
	fmt.Println("10", u == v)
	v.i = int64(1)
	fmt.Println("11", u == v, any(u) == any(v))
	v = u
	v.f[1] = 3
	fmt.Println("12", u == v, u.f)
	fmt.Println("13", Pair[string]{"a", "b"} == Pair[string]{"a", "b"}, Pair[any]{1, "x"} == Pair[any]{1, "x"}, Pair[any]{1, 2} == Pair[any]{int8(1), 2})
	m1, m2 := M1{1, 2}, M2{1, 2}
	fmt.Println("14", m1 == M1(m2), any(m1) == any(m2), any(m1) == any(M3{1, 2}), M3(m1) == M3{1, 2})
	an := struct{ a, b int }{1, 2}
	m1 = an
	an.a = 3
	fmt.Println("15", m1, an, m1 == an, m1 == struct{ a, b int }{1, 2})
	var x any = struct{ a, b int }{1, 2}
	_, ok := x.(struct{ a, b int })
	_, ok2 := x.(struct{ a, c int })
	_, ok3 := x.(M1)
	fmt.Println("16", ok, ok2, ok3)
	switch x.(type) {
	case struct{ b, a int }:
		fmt.Println("17 ba")
	case struct{ a, b int }:
		fmt.Println("17 ab")
	}
	r := Rec{Name: "a"}
	r.Sub.V = []int{1}
	r2 := r
	r2.Sub.V[0] = 2
	r2.Sub.V = append(r2.Sub.V, 3)
	fmt.Println("18", r, r2, reflect.DeepEqual(r, r2))
	fmt.Printf("19 %+v %#v\n", b, m1)
	fmt.Printf("20 %v %+v %T\n", an, c.A2, an)
	mk := map[any]string{m1: "m1", m2: "m2", M3(m1): "m3", [2]int{1, 2}: "arr", 1: "i", int8(1): "i8", "1": "s", 1.0: "f"}
	fmt.Println("21", len(mk), mk[M1{1, 2}], mk[M2{1, 2}], mk[M3{1, 2}], mk[[2]int{1, 2}], mk[int8(1)], mk[1.0])
	delete(mk, any(M2{1, 2}))
	_, ok = mk[m2]
	fmt.Println("22", len(mk), ok)
	ps := []*A{{1}, {2}}
	for _, p := range ps {
		p.Set(p.x * 10)
	}
	as := []A{{1}, {2}}
	for i := range as {
		p := &as[i]
		p.Set(p.x * 10)
	}
	fmt.Println("23", ps[0].x, ps[1].x, as)
	sm := map[string]A{"a": {1}}
	t := sm["a"]
	t.Set(9)
	fmt.Println("24", sm, t, sm["a"].Name(), sm["zz"].Name())
	func() {
		defer func() { fmt.Println("25", recover()) }()
		var c2 C
		fmt.Println(c2.Name())
	}()
	func() {
		defer func() { fmt.Println("26", recover() != nil) }()
		var e2 EI
		fmt.Println(e2.Name())
	}()
	func() {
		defer func() { fmt.Println("27", recover()) }()
		fmt.Println(U{i: []int{1}, s: "a"} == U{i: []int{1}, s: "b"})
		fmt.Println(any(func() {}) == any(1))
		fmt.Println(U{i: func() {}} == U{i: func() {}})
	}()
	z := struct {
		A
		B2 struct{ q [2]int }
	}{}
	z.x = 1
	z.B2.q[1] = 2
	y := z
	y.x, y.B2.q[1] = 3, 4
	fmt.Println("28", z, y, z == y)
	fmt.Println("29", d.C.B == &b, d.C == c, d.C.A2 == A2{3})
	pd := &d
	pd.C.A2.y = 30
	pd.C = C{&B{A{1}, "n"}, A2{1}}
	fmt.Println("30", d.x, d.Y(), b.x)
}
