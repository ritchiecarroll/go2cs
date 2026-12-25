package main

import (
	"errors"
	"fmt"
)

type Base struct {
	id  int
	arr [2]int
}

func (b Base) ID() int     { return b.id }
func (b *Base) SetID(i int) { b.id = i }
func (b Base) Arr() [2]int { return b.arr }

type Mid struct {
	Base
	name string
}
type Top struct {
	*Mid
	Base2
}
type Base2 struct{ z int }

func (b *Base2) Inc() { b.z++ }

type ider interface{ ID() int }
type setter interface{ SetID(int) }
type N struct {
	v    int
	next *N
}
type Blank struct {
	a int
	_ int
	b int
}
type Emp struct{}
type F struct {
	f  float64
	i  any
	e  Emp
	in struct{ a, b string }
}
type MyErr struct{ code [2]int }

func (m MyErr) Error() string { return fmt.Sprint(m.code) }

type PErr struct{ c int }

func (m *PErr) Error() string { return "p" }

type Counter int

func (c *Counter) Inc() Counter { *c++; return *c }
func (c Counter) Plus(n int) Counter { return c + Counter(n) }

type Fn func(int) int

func (f Fn) Twice(i int) int { return f(f(i)) }

func main() {
	b := Base{id: 1, arr: [2]int{1, 2}}
	f := b.ID
	g := b.SetID
	h := b.Arr
	b.id = 5
	b.arr[0] = 9
	fmt.Println("01", f(), h(), b)
	g(7)
	fmt.Println("02", b.id, f())
	m := Mid{b, "m"}
	mf, mg := m.ID, m.SetID
	m.id = 50
	fmt.Println("03", mf(), b.id)
	mg(60)
	fmt.Println("04", m.id, m)
	t := Top{Mid: &m}
	tf, tg, ti := t.ID, t.SetID, t.Inc
	m = Mid{Base{id: 70}, "new"}
	fmt.Println("05", tf(), t.id, t.name)
	tg(80)
	ti()
	fmt.Println("06", m.id, t.z)
	t2 := t
	t2.SetID(90)
	t2.Inc()
	fmt.Println("07", t.id, t2.id, t.z, t2.z)
	e1 := Base.ID
	e2 := (*Base).SetID
	e2(&b, 11)
	fmt.Println("08", e1(b), (*Base).ID(&b), Mid.ID(m), (*Mid).Arr(&m))
	var i ider = b
	b.id = 12
	fmt.Println("09", i.ID(), i.(Base).id, i == ider(Base{id: 11, arr: [2]int{9, 2}}))
	var j ider = &b
	b.id = 13
	fmt.Println("10", j.ID(), j == ider(&b))
	j.(setter).SetID(14)
	_, ok := i.(setter)
	fmt.Println("11", b.id, ok)
	n := &N{v: 1}
	n.next = &N{v: 2, next: n}
	*n = N{v: 3, next: n.next}
	fmt.Println("12", n.next.next.v, n.next.next == n)
	n.next, n = n, n.next
	fmt.Println("13", n.v, n.next.v)
	pp := &n
	(*pp).v = 40
	*pp = &N{v: 41}
	fmt.Println("14", n.v, **pp)
	x := Blank{a: 1, b: 2}
	y := Blank{1, 3, 2}
	fmt.Println("15", x == y, any(x) == any(y), map[Blank]int{x: 1}[y])
	nan := 0.0
	nan = nan / nan
	f1, f2 := F{f: 0}, F{f: -1 / (1 / nan)}
	fmt.Println("16", f1 == f2, F{f: nan} == F{f: nan}, F{i: 1} == F{i: int8(1)}, F{i: "a"} == F{i: "a"})
	neg := 0.0
	neg = -neg
	negz := -1.0 * 0
	z := 0.0
	nz := z * -1
	fmt.Println("17", z == nz, F{f: z} == F{f: nz}, [1]float64{z} == [1]float64{nz}, map[float64]int{z: 1}[nz], neg, negz, 1/nz)
	fmt.Println("18", map[F]int{{f: z}: 1}[F{f: nz}], map[[1]float64]int{{z}: 1}[[1]float64{nz}], len(map[any]int{z: 1, nz: 2}))
	mm := map[float64]int{nan: 1}
	mm[nan] = 2
	_, ok = mm[nan]
	fmt.Println("19", len(mm), ok)
	func() {
		defer func() { fmt.Println("20", recover()) }()
		fmt.Println(F{i: []int{1}} == F{i: []int{1}})
	}()
	func() {
		defer func() { fmt.Println("21", recover()) }()
		fmt.Println("21a", F{f: 1, i: []int{1}} == F{f: 2, i: []int{1}})
		fmt.Println(map[any]int{[]int{1}: 1})
	}()
	var err error = MyErr{[2]int{1, 2}}
	w := fmt.Errorf("w: %w", err)
	var me MyErr
	fmt.Println("22", errors.Is(w, MyErr{[2]int{1, 2}}), errors.As(w, &me), me)
	me.code[0] = 9
	fmt.Println("23", err, me)
	pe := &PErr{1}
	fmt.Println("24", errors.Is(fmt.Errorf("%w", pe), pe), errors.Is(pe, &PErr{1}), error(pe) == error(&PErr{1}))
	var np *PErr
	var ne error = np
	fmt.Println("25", ne == nil, ne == error((*PErr)(nil)), np == nil)
	c := Counter(1)
	ci := c.Inc
	cp := c.Plus
	ci()
	ci()
	fmt.Println("26", c, cp(1), Fn(func(i int) int { return i * 3 }).Twice(2))
	cs := []Counter{1, 2}
	cs[1].Inc()
	q := &cs[0]
	q.Inc()
	fmt.Println("27", cs)
	arr := [2]Counter{}
	for i := range arr {
		arr[i].Inc()
	}
	for _, v := range arr {
		v.Inc()
	}
	fmt.Println("28", arr)
	bs := []Base{{id: 1}, {id: 2}}
	for _, v := range bs {
		v.SetID(100)
	}
	for i := range bs {
		bs[i].SetID(i + 10)
	}
	fmt.Println("29", bs)
	var fns []func()
	for _, v := range bs {
		fns = append(fns, func() { v.id++; fmt.Print(v.id, " ") })
	}
	fmt.Print("30 ")
	fns[0]()
	fns[0]()
	fns[1]()
	fmt.Println(bs[0].id)
	as := struct {
		Base
		x []int
	}{Base{id: 3}, []int{1}}
	as2 := as
	as2.id, as2.arr[1], as2.x[0] = 4, 5, 6
	fmt.Println("31", as, as2)
	var u struct{ p, q *int }
	k := 1
	u.p, u.q = &k, &k
	*u.p = 2
	fmt.Println("32", *u.q, u.p == u.q, u == struct{ p, q *int }{&k, &k})
	for i := range 2 {
		defer func(b Base) { fmt.Println("33", i, b.id, b.arr) }(b)
		b.id += 100
		b.arr[1] += 100
	}
	defer b.SetID(1)
	defer fmt.Println("34", b)
	defer m.Base.SetID(5)
}
