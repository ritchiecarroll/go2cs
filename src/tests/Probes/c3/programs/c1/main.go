package main

import (
	"errors"
	"fmt"
)

type P struct {
	a int8
	_ int32
	b int64
	_ [3]byte
}
type Base struct {
	id   int
	tags [2]string
}

func (b Base) ID() int      { return b.id }
func (b *Base) SetID(i int) { b.id = i }
func (b Base) With(i int) Base {
	b.id = i
	b.tags[0] = "w"
	return b
}

type D1 struct {
	Base
	name string
}
type D2 struct {
	*D1
	id string
}
type Val interface{ ID() int }
type E struct {
	Val
	x int
}
type A1 = struct{ X, Y int }
type A2 struct{ X, Y int }
type Tree struct {
	l, r *Tree
	b    Base
}
type F struct {
	f float64
	i any
}

func give() D1             { return D1{Base{1, [2]string{"a", "b"}}, "n"} }
func change(d D1) D1       { d.tags[1] = "changed"; d.id = 5; return d }
func named() (d D1)        { defer func() { d.id = 9; d.tags[0] = "def" }(); d = give(); return d }
func multi() (D1, D1)      { d := give(); return d, d }
func isPair(v any) string {
	switch v.(type) {
	case struct{ X, Y int }:
		return "anon"
	case A2:
		return "A2"
	case struct {
		X, Y int `k:"v"`
	}:
		return "tagged"
	}
	return "?"
}
func try(f func()) (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = fmt.Sprint(r)
		}
	}()
	f()
	return "ok"
}

func main() {
	p, q := P{a: 1, b: 2}, P{a: 1, b: 2}
	fmt.Println("01", p == q, any(p) == any(q), p == P{a: 1, b: 3})
	mp := map[P]int{p: 1}
	mp[q]++
	fmt.Println("02", mp[p], len(mp))
	d := give()
	e := d
	e.tags[0] = "z"
	e.id = 2
	fmt.Println("03", d, e, d == e)
	f := change(d)
	fmt.Println("04", d, f)
	fmt.Println("05", named())
	g, h := multi()
	g.tags[0] = "g"
	fmt.Println("06", g, h)
	// stores
	sl := []D1{d, d}
	sl[0].tags[0] = "s0"
	d.tags[0] = "orig"
	fmt.Println("07", sl, d)
	m := map[int]D1{1: d}
	d.tags[0] = "orig2"
	x := m[1]
	x.tags[0] = "x"
	fmt.Println("08", m, x)
	ch := make(chan D1, 2)
	ch <- d
	ch <- d
	d.tags[0] = "orig3"
	c1, c2 := <-ch, <-ch
	c1.tags[0] = "c1"
	fmt.Println("09", c1, c2, d)
	var i any = d
	d.tags[0] = "orig4"
	j := i.(D1)
	j.tags[0] = "j"
	fmt.Println("10", i, j, i == any(j), i.(D1).tags[0])
	fmt.Println("11", d.With(8), d)
	var v Val = d
	d.id = 1000
	fmt.Println("12", v.ID(), d.ID())
	d2 := D2{&d, "str"}
	d2.SetID(33)
	d2.tags[1] = "viaD2"
	d3 := d2
	d3.tags[0] = "viaD3"
	fmt.Println("13", d2.id, d2.D1.id, d, d2.ID(), d3 == d2)
	ee := E{d, 1}
	ef := ee
	d.id = 7
	fmt.Println("14", ee.ID(), ee == ef, ee == E{d, 1})
	ee.Val = &d
	d.id = 8
	fmt.Println("15", ee.ID(), ef.ID())
	fmt.Println("16", isPair(A1{1, 2}), isPair(A2{1, 2}), isPair(struct{ X, Y int }{1, 2}), isPair(struct {
		X, Y int `k:"v"`
	}{}), isPair(struct{ X, Y int64 }{}))
	var an struct{ X, Y int } = A2{3, 4}
	a2 := A2(an)
	an.X = 5
	fmt.Println("17", an, a2, an == a2)
	var af any = an
	_, ok := af.(A1)
	fmt.Printf("18 %v %T %v\n", ok, af, af == any(A1{5, 4}))
	nan := F{f: 0}
	nan.f = nan.f / nan.f
	n2 := nan
	fmt.Println("19", nan == n2, any(nan) == any(n2), F{i: 1} == F{i: int8(1)}, F{i: "a"} == F{i: "a"})
	negz := 0.0
	negz = -negz
	fmt.Println("20", F{f: 1 / (negz - 1) * 0} == F{f: 0})
	fmt.Println("21", try(func() { fmt.Println(F{i: []int{1}} == F{i: []int{1}}) }))
	fmt.Println("22", try(func() { m := map[any]int{}; m[F{i: map[int]int{}}] = 1 }))
	fmt.Println("23", try(func() { fmt.Println(F{f: 1, i: []int{1}} == F{f: 2, i: []int{1}}) }))
	t := Tree{b: Base{id: 1}}
	t2 := t
	t.l = &t2
	t2.b.tags[0] = "t2"
	t3 := *t.l
	t3.b.tags[0] = "t3"
	*t.l = t
	fmt.Println("24", t.b, t2.b, t3.b, t2.l == &t2)
	// composite array of struct
	ar := [2]Base{{id: 1}, {id: 2}}
	br := ar
	br[0].tags[0] = "q"
	pb := &ar[0]
	pb.tags[1] = "pb"
	ar[1] = *pb
	pb.tags[1] = "pb2"
	fmt.Println("25", ar, br, ar == br)
	for _, b := range ar {
		b.tags[0] = "loop"
		b.SetID(99)
	}
	fmt.Println("26", ar)
	for i := range ar {
		ar[i].SetID(i * 7)
	}
	fmt.Println("27", ar)
	fn := ar[0].ID
	fs := ar[0].SetID
	ar[0].id = 500
	fmt.Println("28", fn())
	fs(501)
	fmt.Println("29", ar[0].id)
	err1, err2 := errors.New("a"), errors.New("a")
	fmt.Println("30", err1 == err2, err1 == err1)
	type loc struct{ e struct{} }
	fmt.Println("31", loc{} == loc{}, struct{}{} == struct{}{}, any(struct{}{}) == any(struct{}{}), any(struct{}{}) == any(loc{}))
	mk := map[any]string{A2{1, 2}: "A2", A1{1, 2}: "A1", [2]int{1, 2}: "arr", 1: "int", int64(1): "i64", "1": "s", 1.0: "f"}
	fmt.Println("32", len(mk), mk[A1{1, 2}], mk[A2{1, 2}], mk[[2]int{1, 2}], mk[1], mk[int64(1)], mk[float64(1)], mk[int32(1)] == "")
	sw := struct {
		a, b Base
	}{Base{id: 1}, Base{id: 2}}
	sw.a, sw.b = sw.b, sw.a
	sw.a.tags[0] = "swap"
	fmt.Println("33", sw)
	pp := &sw.a
	*pp = sw.b
	sw.b.tags[0] = "bb"
	fmt.Println("34", sw)
	arrs := map[string][]Base{}
	arrs["a"] = append(arrs["a"], ar[0])
	arrs["a"][0].id = -1
	arrs["a"] = append(arrs["a"], arrs["a"][0])
	arrs["a"][1].tags[1] = "second"
	fmt.Println("35", arrs, ar[0])
	cl := func() Base { return ar[0] }
	cv := cl()
	cv.tags[0] = "cv"
	fmt.Println("36", ar[0], cv)
	cond := ar[0]
	if cond.id > 0 {
		cond = ar[1]
	}
	cond.tags[0] = "cond"
	fmt.Println("37", ar[1])
	fmt.Printf("38 %+v %#v\n", sw, d)
	fmt.Println("39", Base{1, [2]string{"a", "b"}} == Base{1, [2]string{"a", "b"}}, D1{} == D1{name: ""})
	var nilv Val
	fmt.Println("40", try(func() { E{nilv, 1}.ID() }))
}
