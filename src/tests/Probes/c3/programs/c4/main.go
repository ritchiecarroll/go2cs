package main

import "fmt"

type NA [2]int
type NB NA
type Emb struct {
	NA
	k int
}
type PEmb struct {
	*Emb
	z [2]string
}
type M map[[2]int]int
type Key struct {
	p [2]int
	s string
}
type NS []NA
type Fn func([2]int) [2]int
type G struct {
	cells [2][2]int
	f     Fn
	next  *G
}

func (n NA) Sum() int      { return n[0] + n[1] }
func (n *NA) Zero()        { *n = NA{} }
func (n NA) Inc() NA       { n[0]++; return n }
func (g *G) Row(i int) *[2]int { return &g.cells[i] }
func (g *G) Swap()         { g.cells[0], g.cells[1] = g.cells[1], g.cells[0] }
func (g G) Clone() *G      { return &g }
func mod(a *[2][2]int)     { a[1] = a[0]; a[0][0] = 9 }
func byval(a [2][2]int) [2][2]int { a[1][1] = 7; return a }
func parts() (a, b [2]int) { a[0] = 1; b = a; b[1] = 2; return }

func main() {
	m := M{}
	k := [2]int{1, 1}
	m[k] = 1
	k[0] = 2
	m[k]++
	m[k]++
	k[0] = 3
	fmt.Println("01", len(m), m[[2]int{1, 1}], m[[2]int{2, 1}], m)
	mk := map[Key]int{}
	kk := Key{k, "a"}
	mk[kk] = 5
	kk.p[0] = 0
	mk[kk] = 6
	kk.p[1] = 0
	fmt.Println("02", len(mk), mk)
	n := NA{1, 2}
	b := NB(n)
	u := [2]int(n)
	n2 := NA(u)
	b[0], u[1], n2[0] = 10, 20, 30
	fmt.Println("03", n, b, u, n2)
	var un [2]int = n
	un[0] = 40
	n = un
	un[1] = 41
	fmt.Println("04", n, un)
	e := Emb{n, 1}
	e2 := e
	e2.NA[0] = 50
	e2.Zero()
	e.NA = e.Inc()
	fmt.Println("05", e, e2, e.Sum(), e == e2)
	pe := PEmb{&e, [2]string{"a", "b"}}
	pe2 := pe
	pe2.z[0] = "c"
	pe2.NA[1] = 60
	fmt.Println("06", *pe.Emb, pe.z, pe2.z, pe.Sum())
	s := NS{n, n}
	s[0][0] = 70
	s2 := append(s, s[0])
	s2[2][1] = 71
	fmt.Println("07", s, s2, n)
	g := G{cells: [2][2]int{{1, 2}, {3, 4}}}
	r0 := g.Row(0)
	g.Swap()
	r0[1] = 80
	fmt.Println("08", g.cells, *r0)
	cg := g.Clone()
	cg.cells[0][0] = 81
	g.next = cg
	gg := *g.next
	gg.cells[0][0] = 82
	fmt.Println("09", g.cells, cg.cells, gg.cells)
	mod(&g.cells)
	x := byval(g.cells)
	fmt.Println("10", g.cells, x, *r0)
	p1, p2 := parts()
	p1[1] = 3
	fmt.Println("11", p1, p2)
	g.f = func(a [2]int) [2]int { a[0], a[1] = a[1], a[0]; return a }
	y := g.f(p2)
	fmt.Println("12", y, p2, g.f(g.f(p2)) == p2)
	// op-assign, inc on nested
	g.cells[1][0] += 5
	g.cells[1][1]++
	(*g.Row(1))[0] *= 2
	fmt.Println("13", g.cells)
	// array of slices, slices sharing
	as := [2][]int{{1, 2}, {3}}
	as2 := as
	as2[0][0] = 9
	as2[1] = nil
	fmt.Println("14", as, as2)
	am := [1]map[string]int{{"a": 1}}
	am2 := am
	am2[0]["a"] = 2
	fmt.Println("15", am, am2)
	// ptr array elements
	i1, i2 := 1, 2
	ap := [2]*int{&i1, &i2}
	ap2 := ap
	*ap2[0] = 11
	ap2[1] = &i1
	fmt.Println("16", *ap[0], *ap[1], *ap2[1], ap == ap2)
	// slices 3-index etc.
	base := [6]int{0, 1, 2, 3, 4, 5}
	s1 := base[1:3:4]
	s1 = append(s1, 10)
	s1 = append(s1, 11)
	s1[0] = 12
	fmt.Println("17", base, s1, len(base[2:]), cap(base[2:4]), cap(base[2:4:5]))
	s3 := base[:]
	s4 := s3[2:4]
	s5 := s4[1:4]
	s5[2] = 100
	fmt.Println("18", base, s5, cap(s5), len(s4[:0]), s4[:0] == nil)
	var ns []int
	ns2 := ns[:]
	ns3 := ns[0:0]
	fmt.Println("19", ns2 == nil, ns3 == nil, append([]int{}, ns...) == nil, append(ns, ns...) == nil, len(ns[:0]))
	es := []int{}
	fmt.Println("20", es[:0] == nil, es[0:] == nil)
	// copy string and self append
	sa := []int{1, 2, 3}
	sa = append(sa, sa...)
	sa = append(sa[:1], sa...)
	fmt.Println("21", sa)
	sb := make([]int, 3, 10)
	sc := append(sb[:1], sb[:3]...)
	sb[2] = 5
	sc[1] = 6
	fmt.Println("22", sb, sc, sb[:5])
	mm := make([][]int, 3)
	row := make([]int, 0, 9)
	for i := range mm {
		for j := range 3 {
			row = append(row, i*j)
		}
		mm[i] = row[i*3 : (i+1)*3 : (i+1)*3]
	}
	mm[0] = append(mm[0], 77)
	fmt.Println("23", mm, row)
	func() {
		defer func() { fmt.Println("24", recover()) }()
		j := 5
		_ = base[j : j-1 : 6]
	}()
	func() {
		defer func() { fmt.Println("25", recover()) }()
		j := 7
		_ = s4[:j]
	}()
	func() {
		defer func() { fmt.Println("26", recover()) }()
		_ = [3]int(s4)
	}()
	func() {
		defer func() { fmt.Println("27", recover(), s4) }()
		j := 4
		s4[0], s4[j] = 1000, 2
	}()
	func() {
		defer func() { fmt.Println("28", recover()) }()
		n := -1
		_ = make([]int, n)
	}()
	a2 := [...]int{9: 1}
	lab := [3]string{1: "one", 2: "two"}
	const c = 2
	a3 := [c + 1]int{c: 5}
	fmt.Println("29", len(a2), lab, a3, len([c]struct{}{}))
	type pt struct{ x, y int }
	grid := map[pt][2]pt{{1, 2}: {{3, 4}, {5, 6}}}
	gv := grid[pt{1, 2}]
	gv[0].x = 100
	grid[pt{0, 0}] = gv
	gv[1].y = 101
	fmt.Println("30", grid)
	sp := []*[2]int{{1, 2}, {3, 4}}
	sp[0], sp[1] = sp[1], sp[0]
	*sp[0], *sp[1] = *sp[1], *sp[0]
	fmt.Println("31", *sp[0], *sp[1])
	sm := []map[string][2]int{{"a": {1, 2}}}
	t := sm[0]["a"]
	t[0]++
	sm[0]["a"] = t
	t[0]++
	fmt.Println("32", sm)
	for i, v := range [2][2]int{{1, 2}, {3, 4}} {
		v[i] = 0
		fmt.Print(v)
	}
	arr := [3][2]int{}
	for i, v := range arr {
		arr[2] = [2]int{i, 5}
		if i == 2 {
			fmt.Println(" 33", v, arr)
		}
	}
	var iface interface{ Sum() int } = n
	n[0] = 1000
	pn := &n
	var if2 interface{ Sum() int } = pn
	n[1] = 1
	fmt.Println("34", iface.Sum(), if2.Sum(), iface == interface{ Sum() int }(NA{40, 2}))
	f := n.Sum
	z := pn.Zero
	inc := NA.Inc
	in := inc(n)
	z()
	fmt.Println("35", f(), n, in)
}
