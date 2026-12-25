package main

import "fmt"

type Arr [3]int
type S struct {
	a [3]int
	b []int
	m map[string][3]int
	p *[3]int
	i any
	n struct{ a [3]int }
}

func (s S) val() [3]int   { return s.a }
func (s *S) ptr() *[3]int { return &s.a }
func (a Arr) Inc() Arr    { a[0]++; return a }
func (a *Arr) PInc()      { a[0]++ }
func chk(a [3]int, p *[3]int) [3]int { p[0] = 42; return a }
func multi(a, b [3]int, rest ...any) { a[0], b[0] = 1, 2; fmt.Println(a, b, rest) }
func outer(a [3]int) (f func(), g func() [3]int) {
	return func() { a[1]++ }, func() [3]int { return a }
}

func main() {
	a := [3]int{1, 2, 3}
	s := S{a: a, m: map[string][3]int{"x": a}, p: &a, i: a}
	a[0] = 10
	fmt.Println("01", s.a, s.m, *s.p, s.i)
	s.n.a = *s.p
	a[1] = 20
	s.b = s.n.a[:]
	s.b[2] = 30
	fmt.Println("02", s.n, a)
	t := s
	t.n.a[0] = 0
	t.b[0] = 5
	fmt.Println("03", s.n, t.n, t.b)
	v := s.val()
	v[0] = 77
	s.ptr()[1] = 78
	fmt.Println("04", s.a, v)
	fmt.Println("05", chk(a, &a), a)
	multi(a, a, a, &a == s.p)
	fmt.Println("06", a)
	f, g := outer(a)
	f()
	f()
	g1 := g()
	g1[0] = 0
	fmt.Println("07", g(), a, g1)
	x := Arr(a)
	y := x.Inc()
	x.PInc()
	x.PInc()
	z := [3]int(x)
	z[2] = 0
	fmt.Println("08", a, x, y, z)
	inc := x.Inc
	x[0] = 1000
	fmt.Println("09", inc(), Arr.Inc(x))
	p := &x
	q := *p
	p.PInc()
	*p = p.Inc()
	fmt.Println("10", q, x)
	arrs := [2][3]int{a, a}
	arrs[0][0] = 1
	b := arrs[1]
	b[0] = 2
	c := arrs
	c[1] = b
	b[0] = 3
	fmt.Println("11", arrs, c, b)
	lit := []([3]int){a, 2: a}
	lit[0][0] = 4
	ml := map[string][3]int{"a": a, "b": a}
	ma := ml["a"]
	ma[0] = 5
	al := [...][3]int{1: a}
	al[1][0] = 6
	sl := S{a: a, n: struct{ a [3]int }{a}}
	sl.a[0], sl.n.a[0] = 7, 8
	pl := &S{a: a}
	pl.a[0] = 9
	fmt.Println("12", lit, ml, ma, al, sl.a, sl.n, pl.a, a)
	var i any = a
	j := i.([3]int)
	j[0] = 11
	k, _ := i.([3]int)
	k[0] = 12
	fmt.Println("13", i, j, k)
	is := []any{a, i}
	a[0] = 13
	is2 := append(is, a)
	a[0] = 14
	mi := map[string]any{"a": a}
	a[0] = 15
	fmt.Println("14", is2, mi, is[0] == is[1])
	cond := a
	if true {
		cond = arrs[1]
	}
	cond[0] = 16
	fmt.Println("15", arrs[1], cond)
	for _, r := range arrs {
		r[0] = 17
	}
	for i, r := range arrs {
		arrs[1][2] = 1000 + i
		fmt.Print(r, " ")
	}
	fmt.Println("16", arrs)
	for _, r := range arrs[:] {
		arrs[1][2]++
		fmt.Print(r, " ")
	}
	fmt.Println("17", arrs)
	a, b = b, a
	b[1] = 18
	fmt.Println("18", a, b)
	a, b, c[0] = c[0], a, b
	a[2] = 19
	fmt.Println("19", a, b, c)
	pp := []*[3]int{&a, &b}
	*pp[0], *pp[1] = *pp[1], *pp[0]
	pp[0][0] = 20
	fmt.Println("20", a, b)
	w := *pp[1]
	pw := &w
	pw[1] = 21
	fmt.Println("21", b, w)
	fn := map[string]func([3]int) [3]int{"id": func(a [3]int) [3]int { return a }}
	id := fn["id"](a)
	id[0] = 22
	fmt.Println("22", a, id)
	st := []S{{a: a}, {a: b}}
	st = append(st, st[0])
	st[2].a[0] = 23
	st2 := append([]S{}, st...)
	st2[1].a[0] = 24
	fmt.Println("23", st[0].a, st[1].a, st[2].a, st2[1].a)
	e := [2]struct{ v [2]int }{}
	e1 := e[0]
	e1.v[0] = 1
	e[1] = e1
	e1.v[0] = 2
	fmt.Println("24", e, e1, e == [2]struct{ v [2]int }{{}, {[2]int{1}}})
	type L struct {
		a [2]int
		c *L
	}
	l := L{a: [2]int{1, 2}}
	l.c = &l
	l2 := *l.c
	l2.a[0] = 9
	l.c.a[1] = 8
	fmt.Println("25", l.a, l2.a, l2.c.a)
	big := [1000]int{}
	bg := big
	bg[999] = 1
	fmt.Println("26", big[999], bg[999], big == bg)
	func() {
		a := a
		a[0] = 25
	}()
	fmt.Println("27", a)
	var d1, d2 = a, a
	d1[0] = 26
	fmt.Println("28", a, d1, d2)
	goto end
end:
	switch a := a; {
	case a[0] > 0:
		a[0] = 27
	}
	fmt.Println("29", a, len(a), cap(a[:1]))
	sw := func(v any) any {
		switch t := v.(type) {
		case [3]int:
			t[0]++
			return t
		case Arr:
			t[0] += 2
			return t
		case *[3]int:
			t[0] += 3
			return *t
		}
		return nil
	}
	fmt.Println("30", sw(a), sw(Arr(a)), sw(&a), a)
}
