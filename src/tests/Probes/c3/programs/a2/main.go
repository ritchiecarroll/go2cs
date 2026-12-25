package main

import (
	"fmt"
	"slices"
	"sort"
)

type NA [3]int
type NN [2]NA
type Board struct {
	cells [2][3]byte
	na    NA
	nn    NN
	ps    [2]*int
}
type Emb struct {
	Board
	k int
}

func (n NA) Get(i int) int   { return n[i] }
func (n *NA) Set(i, v int)   { n[i] = v }
func (b Board) Copy() Board  { b.cells[0][0] = 'C'; return b }
func (b *Board) Reset()      { *b = Board{} }
func Clone[T any](x T) T     { y := x; return y }
func SetFirst[T any](s []T, v T) []T { s[0] = v; return s }
func Swap[T any](a, b *T)    { *a, *b = *b, *a }
func Map[T, U any](s []T, f func(T) U) []U {
	var r []U
	for _, v := range s {
		r = append(r, f(v))
	}
	return r
}

type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }
func (s *Stack[T]) Pop() T {
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v
}
func (s *Stack[T]) Top() *T { return &s.items[len(s.items)-1] }

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

func ret2() ([2]int, error) { return garr, nil }

var garr = [2]int{1, 2}
var gg = [2][2]int{{1, 2}, {3, 4}}

func main() {
	// swaps with outstanding aliases
	g := [2][2]int{{1, 2}, {3, 4}}
	r0 := g[0][:]
	p1 := &g[1]
	g[0], g[1] = g[1], g[0]
	r0[0] = 100
	p1[1] = 200
	fmt.Println("01", g, r0, *p1)
	sg := [][2]int{{1, 2}, {3, 4}, {5, 6}}
	r1 := sg[0][:]
	sg[0], sg[2] = sg[2], sg[0]
	r1[1] = 9
	fmt.Println("02", sg, r1)
	slices.Reverse(sg)
	r1[0] = 8
	fmt.Println("03", sg, r1)
	sort.Slice(sg, func(i, j int) bool { return sg[i][0] < sg[j][0] })
	r1[0] = 0
	fmt.Println("04", sg)
	slices.SortFunc(sg, func(a, b [2]int) int { return b[0] - a[0] })
	r1[0] = -1
	fmt.Println("05", sg)
	// rotate-ish
	tmp := sg[0]
	copy(sg, sg[1:])
	sg[2] = tmp
	tmp[0] = 77
	r1[0] = -2
	fmt.Println("06", sg, tmp)
	// named arrays
	var b Board
	b.na.Set(1, 5)
	n := b.na
	n.Set(1, 6)
	pn := &b.nn[1]
	pn.Set(2, 7)
	nn := b.nn
	nn[1][2] = 8
	f := b.na.Set
	h := b.na.Get
	f(0, 11)
	fmt.Println("07", b, n, nn, h(0), b.na.Get(0))
	c := b.Copy()
	fmt.Println("08", b.cells, c.cells, b == c)
	row := b.cells[1][:]
	b2 := b
	b.Reset()
	row[1] = 'R'
	fmt.Println("09", b.cells, b2.cells, row, b2.na)
	e := Emb{Board: b2, k: 1}
	e2 := e
	e2.na[0] = 1
	e2.cells[1][1] = 2
	e2.Board.nn[0][0] = 3
	fmt.Println("10", e, e2)
	pe := &e
	d := *pe
	pe.na[1] = 99
	fmt.Println("11", d.na, e.na, pe.Board == d.Board)
	// generics
	x := [3]int{1, 2, 3}
	y := Clone(x)
	y[0] = 9
	fmt.Println("12", x, y)
	bb := Clone(e)
	bb.na[0] = 1234
	fmt.Println("13", bb.na, e.na)
	gs := SetFirst([][3]int{{0}, {1}}, x)
	x[0] = 50
	gs[0][1] = 51
	fmt.Println("14", gs, x)
	x1, x2 := [2]int{1, 2}, [2]int{3, 4}
	sx1 := x1[:]
	Swap(&x1, &x2)
	sx1[0] = 5
	fmt.Println("15", x1, x2, sx1)
	b3, b4 := Board{na: NA{1}}, Board{na: NA{2}}
	sb3 := b3.na[:]
	Swap(&b3, &b4)
	sb3[1] = 5
	fmt.Println("16", b3.na, b4.na, sb3)
	var st Stack[[2]int]
	st.Push(x1)
	st.Push(x1)
	st.Top()[0] = 6
	pv := st.Pop()
	pv[1] = 7
	st.Push([2]int{0, 0})
	fmt.Println("17", x1, pv, st.items)
	var sp Stack[Pair[string, [2]int]]
	pr := Pair[string, [2]int]{"k", x1}
	sp.Push(pr)
	pr.Val[0] = 1000
	sp.Push(pr)
	sp.items[1].Val[1] = 2000
	fmt.Println("18", sp, pr)
	mp := Map(sg, func(a [2]int) [2]int { a[0] = 0; return a })
	mp2 := Map(sg, func(a [2]int) []int { return a[:] })
	mp2[0][0] = 4444
	fmt.Println("19", sg, mp, mp2)
	// returned global arrays
	ra, _ := ret2()
	ra[0] = 5
	fmt.Println("20", garr, ra)
	lg := gg
	lg[0][0] = 5
	fmt.Println("21", gg, lg)
	// closures and defer
	arr := [2]int{1, 2}
	fn := func(a [2]int) [2]int { a[0]++; return a }
	fmt.Println("22", fn(arr), fn(fn(arr)), arr)
	func() {
		defer fmt.Println("23", arr)
		arr[0] = 10
	}()
	done := make(chan [2]int)
	go func(a [2]int) { a[1] = 33; done <- a }(arr)
	got := <-done
	fmt.Println("24", got, arr)
	select {
	case v := <-func() chan [2]int { c := make(chan [2]int, 1); c <- arr; arr[0] = 11; return c }():
		v[1] = 44
		fmt.Println("25", v, arr)
	}
	// assertion & switch
	var i any = arr
	switch v := i.(type) {
	case [3]int:
		fmt.Println("26 wrong")
	case [2]int:
		v[0] = -1
		fmt.Println("26", v, i)
	}
	switch arr {
	case [2]int{11, 2}:
		fmt.Println("27 match")
	default:
		fmt.Println("27 no")
	}
	_, ok := i.([2]int64)
	_, ok2 := i.([3]int)
	fmt.Printf("28 %v %v %T %v\n", ok, ok2, i, i == any([2]int{11, 2}))
	// append array var twice
	var hist [][2]int
	cur := [2]int{}
	for k := 0; k < 3; k++ {
		cur[0] = k
		hist = append(hist, cur)
	}
	fmt.Println("29", hist)
	hm := map[int][2]int{}
	for k := 0; k < 3; k++ {
		cur[1] = k
		hm[k] = cur
	}
	fmt.Println("30", hm, hm[1][1], hm[9])
	type rec struct {
		buf [4]byte
		n   int
	}
	var recs []rec
	var rc rec
	for k := byte(0); k < 3; k++ {
		rc.buf[k] = k + 1
		rc.n++
		recs = append(recs, rc)
	}
	fmt.Println("31", recs)
	arrOfRec := [2]rec{rc, rc}
	arrOfRec[0].buf[3] = 9
	lit := []rec{rc, {buf: rc.buf}, arrOfRec[0]}
	rc.buf[0] = 100
	lit[2].buf[0] = 101
	fmt.Println("32", arrOfRec, lit, rc)
	mr := map[string]rec{"a": rc}
	v := mr["a"]
	v.buf[1] = 55
	fmt.Println("33", mr, mr["zz"], len(mr["zz"].buf))
	pp := &arr
	for i, v := range pp {
		pp[1] = 90
		fmt.Print(i, v, " ")
	}
	for i := range pp {
		fmt.Print(i, " ")
	}
	fmt.Println("34", len(pp), cap(pp))
	// *p = *q for overlapping arrays
	s := []int{1, 2, 3, 4, 5}
	*(*[3]int)(s[1:]) = *(*[3]int)(s)
	fmt.Println("35", s)
	*(*[3]int)(s) = [3]int(s[2:])
	fmt.Println("36", s)
	z := [3]int{1, 2, 3}
	z = [3]int{z[2], z[1], z[0]}
	fmt.Println("37", z)
	zz := z[:]
	z = [3]int{zz[1], zz[2], zz[0]}
	fmt.Println("38", z, zz)
	var e0 [2][0]int
	e1 := [0][2]int{}
	fmt.Println("39", e0, e1, len(e0[0]), len(e1), e0 == [2][0]int{})
	fmt.Printf("40 %T %T %v %+v\n", e0, e1, [2]any{x1, "s"}, struct{ A [1]string }{[1]string{"q"}})
	a3 := [...]string{2: "c", 0: "a"}
	a4 := []int{5: 1, 2, 1: 7}
	fmt.Printf("41 %q %v %d\n", a3, a4, len(a4))
	var m3 [2][2][2]int
	q := m3[1]
	m3[1][1][1] = 1
	q2 := m3[1][1]
	m3[1][1] = [2]int{4, 5}
	fmt.Println("42", m3, q, q2)
	m3[0] = m3[1]
	m3[1][1][0] = 40
	fmt.Println("43", m3)
	var ifs []any
	for _, a := range hist {
		a[1] = 1
		ifs = append(ifs, a, &a)
	}
	ifs[1].(*[2]int)[0] = 70
	fmt.Println("44", ifs[0], *ifs[1].(*[2]int), ifs[2], *ifs[3].(*[2]int), hist)
}
