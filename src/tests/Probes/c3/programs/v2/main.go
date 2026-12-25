package main

import "fmt"

type Point struct{ X, Y int }
type Line struct{ A, B Point }

func (p Point) Add(q Point) Point { return Point{p.X + q.X, p.Y + q.Y} }
func (p *Point) Scale(k int)      { p.X *= k; p.Y *= k }
func (l *Line) Ends() (*Point, *Point) { return &l.A, &l.B }
func (l Line) Len() int           { return l.B.X - l.A.X }

type Op func(*Point)
type Tree struct {
	L, R *Tree
	V    int
}

func (t *Tree) Insert(v int) *Tree {
	if t == nil {
		return &Tree{V: v}
	}
	if v < t.V {
		t.L = t.L.Insert(v)
	} else {
		t.R = t.R.Insert(v)
	}
	return t
}
func insert(t **Tree, v int) {
	for *t != nil {
		if v < (*t).V {
			t = &(*t).L
		} else {
			t = &(*t).R
		}
	}
	*t = &Tree{V: v}
}
func (t *Tree) Walk(f func(int)) {
	if t != nil {
		t.L.Walk(f)
		f(t.V)
		t.R.Walk(f)
	}
}

type LL struct {
	head *N
	tail **N
}
type N struct {
	v    int
	next *N
}

func NewLL() *LL { l := &LL{}; l.tail = &l.head; return l }
func (l *LL) Push(v int) {
	n := &N{v: v}
	*l.tail = n
	l.tail = &n.next
}
func (l *LL) Remove(v int) {
	for p := &l.head; *p != nil; {
		if (*p).v == v {
			*p = (*p).next
		} else {
			p = &(*p).next
		}
	}
}

func swapp(a, b **int) { *a, *b = *b, *a }
func set(p *any, v any) { *p = v }
func setE(p *error)     { *p = fmt.Errorf("set") }
func do() (n int, err error) {
	defer setE(&err)
	p := &n
	defer func() { *p += 5 }()
	return 1, nil
}

func main() {
	l := Line{Point{1, 2}, Point{3, 4}}
	a, b := l.Ends()
	a.Scale(10)
	*b = a.Add(*b)
	fmt.Println("01", l, l.Len())
	l = Line{}
	fmt.Println("02", *a, *b)
	l.A, l.B = Point{1, 1}, Point{2, 2}
	fmt.Println("03", *a, *b)
	l.A, l.B = l.B, l.A
	*a, *b = *b, *a
	fmt.Println("04", l)
	ops := []Op{func(p *Point) { p.X++ }, func(p *Point) { p.Scale(2) }, func(p *Point) { *p = Point{p.Y, p.X} }}
	for _, o := range ops {
		o(&l.A)
	}
	fmt.Println("05", l)
	var t *Tree
	for _, v := range []int{5, 2, 8, 1} {
		t = t.Insert(v)
	}
	insert(&t, 3)
	insert(&t, 9)
	fmt.Print("06 ")
	t.Walk(func(v int) { fmt.Print(v, " ") })
	fmt.Println(t.L.R.V)
	ll := NewLL()
	for i := range 5 {
		ll.Push(i % 3)
	}
	ll.Remove(0)
	fmt.Print("07 ")
	for n := ll.head; n != nil; n = n.next {
		fmt.Print(n.v, " ")
	}
	fmt.Println()
	x, y := 1, 2
	px, py := &x, &y
	swapp(&px, &py)
	*px = 20
	fmt.Println("08", x, y, *px, *py, px == &y)
	var i any = 1
	set(&i, "s")
	pi := &i
	*pi = 2.5
	fmt.Println("09", i)
	fmt.Println(do())
	xs := []int{1, 2, 3}
	p := &xs
	(*p)[0] = 10
	*p = append(*p, 4)
	q := &(*p)[1]
	*p = (*p)[1:]
	*q = 20
	fmt.Println("11", xs, len(*p))
	m := map[string]*Point{"a": {1, 2}}
	m["a"].X++
	pm := m["a"]
	delete(m, "a")
	pm.Scale(3)
	fmt.Println("12", *pm, len(m))
	mm := &m
	(*mm)["z"] = pm
	fmt.Println("13", m["z"] == pm)
	type S struct {
		p  *int
		pp **int
		s  []*int
		f  func() *int
	}
	s := S{p: &x}
	s.pp = &s.p
	s.s = []*int{s.p, &y}
	s.f = func() *int { return s.p }
	*s.pp = &y
	fmt.Println("14", *s.p, *s.s[0], *s.f(), **s.pp)
	s2 := s
	s2.p = &x
	fmt.Println("15", **s2.pp, *s2.f(), *s2.p)
	for i := range 3 {
		defer func(p *int) { fmt.Println("d", *p, i) }(&i)
		i *= 10
	}
	var ptrs []*int
	for i := 0; i < 3; i++ {
		ptrs = append(ptrs, &i)
	}
	fmt.Println("16", *ptrs[0], *ptrs[1], *ptrs[2], ptrs[0] == ptrs[1])
	var sum int
	acc := &sum
	for _, v := range xs {
		*acc += v
	}
	fmt.Println("17", sum)
	str := "a"
	ps := &str
	*ps += "b"
	bs := *ps
	*ps += "c"
	fmt.Println("18", str, bs)
	nl := &Line{}
	(&nl.A).Scale(2)
	nl.B = nl.A.Add(Point{1, 1})
	pp := &nl.B
	nl2 := *nl
	pp.X = 7
	fmt.Println("19", *nl, nl2, &nl.B == pp, &nl2.B == pp)
	var np *Line
	func() {
		defer func() { fmt.Println("20", recover()) }()
		fmt.Println(np.A)
	}()
	func() {
		defer func() { fmt.Println("21", recover()) }()
		pb := &np.B
		fmt.Println(pb == nil)
	}()
	func() {
		defer func() { fmt.Println("22", recover()) }()
		var arr *[3]int
		_ = arr[:]
		fmt.Println(arr[:] == nil, len(arr))
		_ = &arr[1]
	}()
	w := [3]Point{{1, 1}, {2, 2}, {3, 3}}
	for i, v := range w {
		v.Scale(2)
		w[i].Scale(3)
	}
	for _, v := range &w {
		v.X = 0
	}
	fmt.Println("23", w)
	f := w[1].Scale
	w[1] = Point{1, 1}
	f(5)
	g := w[2].Add
	w[2] = Point{}
	fmt.Println("24", w, g(Point{1, 1}))
	c := new(int)
	d := c
	c = new(int)
	*d = 4
	fmt.Println("25", *c, *d, c == d)
	bb := new([]int)
	*bb = append(*bb, 1, 2)
	fmt.Println("26", len(*bb), *bb)
	fp := &l.A.X
	gp := &l.A
	*gp = Point{100, 200}
	*fp++
	fmt.Println("27", l.A, fp == &gp.X, fp == &l.A.X)
}
