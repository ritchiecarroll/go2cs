package main

import "fmt"

type Inner struct {
	a   int
	arr [3]int
}
type Outer struct {
	Inner
	in  Inner
	pin *Inner
	s   []Inner
	m   map[string]*Inner
}

func (i *Inner) P() *int     { return &i.a }
func (i *Inner) E(k int) *int { return &i.arr[k] }
func id(p *int) *int          { return p }

type Big struct{ o [2]Outer }

func main() {
	o := Outer{pin: &Inner{}, s: make([]Inner, 2), m: map[string]*Inner{"k": {}}}
	fmt.Println("01", &o.a == &o.Inner.a, o.P() == &o.a, &o.in.a == o.in.P(), &o.a == &o.in.a)
	fmt.Println("02", &o.arr[1] == o.E(1), &o.arr[1] == &o.Inner.arr[1], &o.arr[0] == &o.arr[1], &o.in.arr[2] == o.in.E(2))
	fmt.Println("03", o.pin.P() == &o.pin.a, &o.s[1].arr[0] == o.s[1].E(0), &o.m["k"].a == o.m["k"].P())
	m := map[*int]string{&o.a: "a", &o.in.arr[1]: "ia1", &o.s[0].a: "s0"}
	fmt.Println("04", m[o.P()], m[o.in.E(1)], m[o.s[0].P()], m[&o.s[1].a] == "")
	po := &o
	fmt.Println("05", &po.a == &o.a, &po.in == &o.in, &(*po).in.arr == &o.in.arr, po.pin == o.pin)
	sl := o.arr[:]
	fmt.Println("06", &sl[2] == &o.arr[2], &sl[1:][0] == &o.arr[1], &sl[0] == o.E(0))
	sl2 := append(sl[:1], 5)
	fmt.Println("07", &sl2[1] == &o.arr[1], o.arr)
	b := &Big{}
	b.o[1] = o
	pi := &b.o[1].in.arr[2]
	b.o[1].in = Inner{a: 1, arr: [3]int{1, 2, 3}}
	fmt.Println("08", *pi, pi == &b.o[1].in.arr[2])
	b.o[1] = Outer{}
	fmt.Println("09", *pi)
	*b = Big{}
	b.o[1].in.arr[2] = 9
	fmt.Println("10", *pi)
	b.o[0], b.o[1] = b.o[1], b.o[0]
	fmt.Println("11", *pi, b.o[0].in.arr[2])
	x, y := 1, 1
	px, py := &x, &y
	ppx := &px
	fmt.Println("12", px == py, *px == *py, *ppx == px, ppx == &px)
	*ppx = py
	*px = 5
	fmt.Println("13", x, y, px == &y)
	arrp := [2]*int{&x, &y}
	fmt.Println("14", arrp == [2]*int{&x, px}, arrp[1] == px, id(&x) == arrp[0])
	type K struct {
		p *int
		q any
	}
	km := map[K]int{{&x, &y}: 1}
	fmt.Println("15", km[K{&x, py}], km[K{&y, &x}])
	var a1, a2 any = &o.in, &o.in
	fmt.Println("16", a1 == a2, a1 == any(&o.Inner), a1.(*Inner) == &o.in)
	s := []int{1, 2, 3}
	t := s[1:]
	fmt.Println("17", &s[1] == &t[0], &s[2] == &t[1], &s[1] == &t[1])
	s2 := append(s, 4)
	fmt.Println("18", &s2[0] == &s[0])
	s3 := append(s[:2:2], 9)
	fmt.Println("19", &s3[0] == &s[0], s[2])
	p := &s[0]
	s = append(s, 1, 2, 3)
	*p = 100
	fmt.Println("20", s[0], *p, t)
	c := o
	fmt.Println("21", &c.a == &o.a, &c.s[0] == &o.s[0], c.pin == o.pin, &c.arr[0] == &o.arr[0])
	f := o.P
	o2 := o
	o2.a = 77
	*f() = 66
	fmt.Println("22", o.a, o2.a)
	fp := (*Inner).P
	fmt.Println("23", fp(&o.Inner) == f(), Inner{a: 3}.a, (&Inner{a: 4}).P() != nil)
	for i := range o.s {
		q := &o.s[i]
		q.arr[i] = i + 1
		defer func() { fmt.Println("31", *q) }()
	}
	fmt.Println("24", o.s)
	var ps []*[3]int
	for i := range o.s {
		ps = append(ps, &o.s[i].arr)
	}
	o.s[0].arr = [3]int{7, 7, 7}
	fmt.Println("25", *ps[0], ps[1][1], ps[0] == &o.s[0].arr)
	*ps[1] = *ps[0]
	ps[1][0] = 8
	fmt.Println("26", o.s)
	mat := [2][2][2]int{}
	pm := &mat[1][0]
	pe := &pm[1]
	mat[1] = [2][2]int{{1, 2}, {3, 4}}
	fmt.Println("27", *pe, *pm, pe == &mat[1][0][1])
	*pe = 20
	pmm := &mat[1]
	cpy := *pmm
	cpy[0][1] = 0
	fmt.Println("28", mat, cpy)
	str := struct{ a, b struct{ v [2]int } }{}
	pv := &str.b.v[1]
	str.a, str.b = str.b, str.a
	str.b.v[1] = 3
	fmt.Println("29", *pv, str)
	str = struct{ a, b struct{ v [2]int } }{}
	fmt.Println("30", *pv)
}
