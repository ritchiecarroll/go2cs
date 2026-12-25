package main

import "fmt"

type Grid [3][3]int
type Row struct {
	id   int
	vals [4]int
}
type Outer struct {
	rows [2]Row
	name string
}
type Named []int
type Vec [3]float64

func (v Vec) Scaled(k float64) Vec {
	for i := range v {
		v[i] *= k
	}
	return v
}
func (v *Vec) Scale(k float64) {
	for i := range v {
		v[i] *= k
	}
}
func mut(a [4]int) [4]int  { a[0] = 99; return a }
func mutP(a *[4]int) *[4]int { a[0] = 77; return a }
func variadic(xs ...int) []int { xs[0] = -1; return xs }
func arrs(xs ...[2]int) { xs[0][0] = 500 }

func main() {
	// growth & aliasing
	s := make([]int, 3, 5)
	a := append(s, 1)
	b := append(s, 2)
	fmt.Println("01", a, b, len(a), cap(a))
	c := s[:2:2]
	d := append(c, 7)
	d[0] = 42
	fmt.Println("02", s, c, d, cap(c))
	e := s[1:3]
	e = append(e, 8, 9)
	fmt.Println("03", s[:5], e, cap(e))
	e = append(e, 10)
	e[0] = -5
	fmt.Println("04", s[:5], e)
	// overlap copy
	o := []int{1, 2, 3, 4, 5, 6}
	n := copy(o[2:], o)
	fmt.Println("05", o, n)
	o = []int{1, 2, 3, 4, 5, 6}
	n = copy(o, o[2:])
	fmt.Println("06", o, n)
	o = append(o[:1], o[2:]...)
	fmt.Println("07", o, o[:6])
	o = append(o[:2], append([]int{100}, o[2:]...)...)
	fmt.Println("08", o)
	// nested arrays overlap
	na := [][2]int{{1, 1}, {2, 2}, {3, 3}, {4, 4}}
	copy(na[1:], na)
	na[0][0] = 9
	fmt.Println("09", na)
	na = append(na[:1], na[2:]...)
	na[1][1] = 55
	fmt.Println("10", na, na[:4])
	na[0], na[1] = na[1], na[0]
	na[0][0] = 11
	fmt.Println("11", na)
	// arrays value semantics
	x := [4]int{1, 2, 3, 4}
	y := x
	y[0] = 10
	z := mut(x)
	p := mutP(&x)
	fmt.Println("12", x, y, z, *p)
	q := *p
	q[1] = 0
	fmt.Println("13", x, q)
	// range copy
	for i, v := range x {
		x[3] = 1000
		if i == 3 {
			fmt.Println("14", v)
		}
	}
	for i, v := range &x {
		x[3] = 2000
		if i == 3 {
			fmt.Println("15", v)
		}
	}
	sl := x[:]
	for i, v := range sl {
		sl = append(sl, v)
		if i == 0 {
			x[1] = 3333
		}
		if i == 1 {
			fmt.Println("16", v, len(sl))
		}
	}
	// channel / map / interface
	ch := make(chan [4]int, 1)
	ch <- x
	x[0] = 1
	r := <-ch
	fmt.Println("17", r, x)
	m := map[string][4]int{"a": x}
	x[0] = 2
	t := m["a"]
	t[1] = 0
	fmt.Println("18", m, t, x)
	var i1 any = x
	x[0] = 3
	i2 := i1
	u := i1.([4]int)
	u[2] = 1
	fmt.Println("19", i1, i2, u, x, i1 == i2, i1 == any(u))
	// nested struct arrays
	ot := Outer{name: "o"}
	ot.rows[0].vals[1] = 5
	ot2 := ot
	ot2.rows[0].vals[1] = 6
	rw := ot.rows
	rw[0].vals[1] = 7
	r0 := ot.rows[0]
	r0.vals[1] = 8
	fmt.Println("20", ot, ot2, rw, r0, ot == ot2)
	var g Grid
	g2 := g
	g2[1][1] = 5
	row := g2[1]
	row[1] = 6
	pr := &g2[1]
	pr[2] = 4
	fmt.Println("21", g, g2, row, *pr)
	for _, rr := range g2 {
		rr[0] = 9
	}
	for i := range g2 {
		rr := &g2[i]
		rr[0]++
	}
	fmt.Println("22", g2)
	// slices of arrays
	sa := make([][3]int, 2, 4)
	sa[0][0] = 1
	sb := append(sa, [3]int{7, 7, 7})
	sb[0][0] = 2
	fmt.Println("23", sa, sb)
	sc := append(sb, sb...)
	sc[0][0] = 3
	sc[3][1] = 4
	fmt.Println("24", sa, sb, sc)
	el := sa[0]
	el[0] = 100
	fmt.Println("25", sa, el)
	arrv := [][2]int{{1, 2}}
	arrs(arrv...)
	fmt.Println("26", arrv)
	aa := [2]int{1, 2}
	arrs(aa)
	fmt.Println("27", aa)
	vs := []int{1, 2, 3}
	w := variadic(vs...)
	fmt.Println("28", vs, w)
	// slicing via pointer
	pa := &[5]int{1, 2, 3, 4, 5}
	ps := pa[1:4]
	ps[0] = 20
	ps2 := pa[1:2:3]
	ps2 = append(ps2, 30)
	ps2 = append(ps2, 40)
	ps2[0] = 1
	fmt.Println("29", *pa, ps, ps2, len(pa), cap(ps))
	// slice to array
	arr4 := [2]int(ps)
	arr4[0] = 0
	ap := (*[2]int)(ps)
	ap[1] = 300
	fmt.Println("30", arr4, *ap, *pa)
	apc := *ap
	apc[0] = 123
	aps := ap[:]
	aps[0] = 456
	fmt.Println("31", apc, aps, len(aps), cap(aps), *pa)
	*ap = [2]int{8, 9}
	fmt.Println("32", *pa)
	// zero length
	var z0 [0]int
	zs := z0[:]
	zp := (*[0]int)([]int(nil))
	zp2 := (*[0]int)([]int{})
	fmt.Println("33", z0, zs == nil, len(zs), zp == nil, zp2 == nil)
	v := Vec{1, 2, 3}
	v2 := v.Scaled(2)
	v.Scale(3)
	f := v.Scaled
	fp := v.Scale
	v[0] = 100
	fp(2)
	fmt.Println("34", v, v2, f(1))
	nn := Named{1, 2, 3}
	nn2 := append(nn[:1], 5)
	fmt.Printf("35 %v %v %T\n", nn, nn2, nn2)
	// array in map w/ struct key
	mk := map[[2]int]string{{1, 2}: "a"}
	k := [2]int{1, 2}
	mk[k] = "b"
	k[0] = 5
	mk[k] = "c"
	fmt.Println("36", mk, len(mk))
	for kk, vv := range mk {
		kk[0] = 1000
		_ = vv
	}
	fmt.Println("37", mk)
	// clear & min
	cl := []([2]int){{1, 1}, {2, 2}}
	cc := cl[:1]
	clear(cc)
	fmt.Println("38", cl)
	// multi assign w/ arrays
	x1, x2 := [2]int{1, 2}, [2]int{3, 4}
	x1, x2 = x2, x1
	x1[0] = 50
	fmt.Println("39", x1, x2)
	fs := func() [2]int { return x1 }
	xx := fs()
	xx[0] = 51
	fmt.Println("40", x1, xx, fs()[0])
	i := 0
	ii := []int{0, 0, 0}
	i, ii[i] = 2, 9
	fmt.Println("41", i, ii)
	struct1 := struct{ a [2]int }{x1}
	struct1.a[0] = 1
	s2l := []struct{ a [2]int }{struct1, {x1}}
	s2l[0].a[0] = 2
	x1[1] = 77
	fmt.Println("42", struct1, s2l, x1)
	arrOfArr := [...][2]int{x1, x2}
	arrOfArr[0][0] = -1
	x2[0] = -2
	fmt.Println("43", arrOfArr, x1, x2)
	mm := map[string]*[2]int{"a": &x1}
	mm["a"][0] = 1234
	fmt.Println("44", x1)
	for _, v := range mm["a"][:1] {
		fmt.Println("45", v)
	}
	defer func(a [2]int) { fmt.Println("46", a, x1) }(x1)
	x1[0] = 4321
}
