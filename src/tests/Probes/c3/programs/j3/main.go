package main

import (
	"fmt"
	"strings"
)

type P struct{ x, y int }
type L struct {
	pts [3]P
	cur *P
	m   map[string]P
}
type Shape interface {
	Move(int)
	At() P
}

func (p *P) Move(d int) { p.x += d }
func (p P) At() P       { return p }

type Q struct {
	P
	tag [2]string
}

type Grid [4]([4]byte)

func (g Grid) String() string {
	var sb strings.Builder
	for _, r := range g {
		sb.Write(r[:])
		sb.WriteByte('/')
	}
	return sb.String()
}
func (g *Grid) Fill(b byte) {
	for i := range g {
		for j := range g[i] {
			g[i][j] = b
		}
	}
}

func swap(a, b *P)         { *a, *b = *b, *a }
func swap3(a, b *[3]int)   { *a, *b = *b, *a }
func ret(p *[3]int) [3]int { return *p }
func both(p *[3]int) (a [3]int, err error) {
	defer func() { p[0] = 100 }()
	return *p, nil
}
func named(p *[3]int) (a [3]int) {
	a = *p
	defer func() { a[0]++ }()
	return a
}

func main() {
	l := L{m: map[string]P{"a": {1, 2}}}
	l.cur = &l.pts[1]
	l.cur.x = 5
	l2 := l
	l2.cur.y = 6
	l2.pts[1].x = 7
	fmt.Println("01", l.pts, l2.pts, l.cur == &l.pts[1], l2.cur == &l2.pts[1])
	swap(&l.pts[0], &l.pts[1])
	fmt.Println("02", l.pts, *l.cur)
	a, b := [3]int{1, 2, 3}, [3]int{4, 5, 6}
	as := a[:]
	swap3(&a, &b)
	fmt.Println("03", a, b, as)
	c := ret(&a)
	c[0] = 0
	d, _ := both(&a)
	e := named(&a)
	fmt.Println("04", a, c, d, e)
	var sh Shape = &l.pts[2]
	sh.Move(3)
	at := sh.At()
	at.x = 99
	fmt.Println("05", l.pts[2], at)
	shs := []Shape{&l.pts[0], &Q{P: P{1, 1}}, &P{}}
	for _, s := range shs {
		s.Move(10)
	}
	fmt.Println("06", l.pts[0], shs[1].At(), shs[2].At(), shs[0] == Shape(&l.pts[0]), shs[2] == Shape(&P{10, 0}))
	var g Grid
	g.Fill('.')
	h := g
	h[1][2] = 'X'
	row := h[1]
	row[0] = 'R'
	pr := &h[2]
	pr[3] = 'P'
	fmt.Println("07", g, h, string(row[:]))
	q1 := Q{P{1, 2}, [2]string{"a", "b"}}
	q2 := q1
	q2.tag[0] = "c"
	q2.x = 9
	fmt.Println("08", q1, q2, q1 == q2, q1 == Q{P{1, 2}, [2]string{"a", "b"}})
	fn := q1.Move
	at2 := q1.At
	q1.P = P{50, 50}
	fn(1)
	fmt.Println("09", q1, at2())
	arr := [3]*P{{1, 1}, {2, 2}, {3, 3}}
	brr := arr
	brr[0].x = 10
	brr[1] = &P{20, 20}
	fmt.Println("10", *arr[0], *arr[1], *brr[1], arr[2] == brr[2], arr == brr)
	pm := map[string]*[2]int{"a": {1, 2}}
	pm["a"][0]++
	x := pm["a"]
	x[1] = 9
	y := *pm["a"]
	y[0] = 100
	fmt.Println("11", *pm["a"], y)
	ms := map[string]struct {
		a [2]int
		n int
	}{}
	t := ms["none"]
	t.a[0] = 3
	ms["k"] = t
	t.a[0] = 4
	fmt.Println("12", ms, ms["none"].a[0], ms["k"].a[0])
	mm := map[int]map[string][2]int{1: {"z": {1, 1}}}
	r := mm[1]["z"]
	r[0] = 5
	mm[1]["y"] = r
	r[0] = 6
	fmt.Println("13", mm)
	ma := map[string][]([2]int){"q": {{1, 2}}}
	ma["q"][0][1] = 7
	mv := ma["q"][0]
	mv[0] = 8
	ma["q"] = append(ma["q"], mv)
	mv[0] = 9
	fmt.Println("14", ma)
	arr2 := [3]int{1, 2, 3}
	for i, v := range arr2 {
		arr2[2] = 10
		if i == 2 {
			fmt.Println("15", v)
		}
	}
	for i, v := range &arr2 {
		arr2[2] = 20
		if i == 2 {
			fmt.Println("16", v)
		}
	}
	for i, v := range arr2[:] {
		arr2[2] = 30
		if i == 2 {
			fmt.Println("17", v)
		}
	}
	sl := []int{1, 2, 3}
	for i, v := range sl {
		if i == 0 {
			sl = append(sl, 4)
			sl[2] = 99
		}
		fmt.Print(v, " ")
	}
	fmt.Println("18", sl)
	st := []struct{ a [2]int }{{}, {}}
	for i, v := range st {
		v.a[0] = i + 1
		st[i].a[1] = v.a[0]
	}
	fmt.Println("19", st)
	pst := &st[0].a
	for _, v := range st[:1] {
		*pst = [2]int{8, 8}
		fmt.Println("20", v.a, st[0].a)
	}
	z1, z2 := struct{}{}, struct{}{}
	fmt.Println("21", z1 == z2, [0]int{} == [0]int{}, len([3]struct{}{}), [3]struct{}{} == [3]struct{}{})
	i, xs := 0, []int{10, 20, 30}
	i, xs[i] = 2, 5
	fmt.Println("22", i, xs)
	xs[0], xs[1], xs[2] = xs[1], xs[2], xs[0]
	fmt.Println("23", xs)
	type node struct {
		next *node
		v    [1]int
	}
	head := &node{v: [1]int{1}}
	head.next = &node{v: [1]int{2}}
	head.next.next = &node{v: [1]int{3}}
	var prev *node
	for head != nil {
		head.next, prev, head = prev, head, head.next
	}
	for n := prev; n != nil; n = n.next {
		fmt.Print(n.v, " ")
	}
	fmt.Println("24")
	pp := &prev.next
	*pp = (*pp).next
	fmt.Println("25", prev.next.v, prev.next.next == nil)
	ppp := &pp
	**ppp = nil
	fmt.Println("26", prev.next == nil)
	u := [2][]int{{1}, {2}}
	v := u
	v[0][0] = 100
	v[1] = nil
	fmt.Println("27", u, v)
	k := [...]string{2: "c", 0: "a"}
	kk := k
	kk[1] = "b"
	fmt.Println("28", len(k), k, kk, k == [3]string{"a", "", "c"})
	fa := [2]func([2]int) [2]int{}
	fa[0] = func(a [2]int) [2]int { a[0]++; return a }
	in := [2]int{1, 1}
	out := fa[0](fa[0](in))
	fmt.Println("29", in, out, fa[1] == nil)
	dc := make(chan [2]int)
	go func(a [2]int) { a[1] = 5; dc <- a; a[1] = 6 }(in)
	fmt.Println("30", <-dc, in)
}
