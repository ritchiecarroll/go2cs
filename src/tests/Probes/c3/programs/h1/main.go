package main

import (
	"cmp"
	"container/list"
	"fmt"
	"maps"
	"slices"
	"sort"
	"sync"
)

type Mat [3][3]int
type K [2]string
type Node struct {
	id   int
	key  [3]int
	kids []*Node
}
type byFirst [][2]int

func (b byFirst) Len() int           { return len(b) }
func (b byFirst) Less(i, j int) bool { return b[i][0] < b[j][0] }
func (b byFirst) Swap(i, j int)      { b[i], b[j] = b[j], b[i] }

func bump(m Mat) Mat   { m[1][1]++; return m }
func bumpP(m *Mat)     { m[1][1]++ }
func (m Mat) T() (r Mat) {
	for i := range m {
		for j := range m[i] {
			r[j][i] = m[i][j]
		}
	}
	return
}
func (m *Mat) Set(i, j, v int) *Mat { m[i][j] = v; return m }
func vals(a ...[2]int) [][2]int     { a[0][0] = 100; return a }
func two() ([2]int, [2]int)         { x := [2]int{1, 2}; return x, x }

var global = [3]int{1, 2, 3}

func getGlobal() [3]int { return global }

func main() {
	s := [][2]int{{3, 1}, {1, 2}, {2, 3}}
	p := &s[0]
	sort.Sort(byFirst(s))
	p[1] = 77
	fmt.Println("01", s, *p)
	s = [][2]int{{3, 1}, {1, 2}, {2, 3}}
	p = &s[0]
	sort.Slice(s, func(i, j int) bool { return s[i][0] < s[j][0] })
	p[1] = 77
	fmt.Println("02", s, *p)
	s = [][2]int{{3, 1}, {1, 2}, {2, 3}}
	p = &s[0]
	slices.SortFunc(s, func(a, b [2]int) int { return cmp.Compare(a[0], b[0]) })
	p[1] = 77
	fmt.Println("03", s, *p)
	s = [][2]int{{3, 1}, {1, 2}, {2, 3}}
	p = &s[0]
	slices.Reverse(s)
	p[1] = 77
	fmt.Println("04", s, *p)
	s = [][2]int{{3, 1}, {1, 2}, {2, 3}}
	c := slices.Clone(s)
	c[0][0] = 55
	fmt.Println("05", s, c)
	s2 := slices.Insert(s, 1, [2]int{8, 8})
	s2[2][0] = 44
	fmt.Println("06", s, s2)
	s3 := slices.Delete(slices.Clone(s), 0, 1)
	s3[0][1] = 33
	fmt.Println("07", s, s3)
	s4 := slices.Compact([][2]int{{1, 1}, {1, 1}, {2, 2}})
	fmt.Println("08", s4, slices.Contains(s4, [2]int{2, 2}), slices.Index(s4, [2]int{2, 2}))
	mm := map[string][2]int{"a": {1, 2}}
	m2 := maps.Clone(mm)
	v := m2["a"]
	v[0] = 9
	m2["b"] = v
	v[0] = 10
	fmt.Println("09", mm, m2)
	r := slices.Repeat([][2]int{{1, 2}}, 3)
	r[0][0] = 9
	fmt.Println("10", r)
	m := Mat{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	n := bump(m)
	fmt.Println("11", m, n, m == n)
	bumpP(&m)
	fmt.Println("12", m == n, m.T(), m.T().T() == m)
	row := m[0]
	row[0] = 100
	rp := &m[0]
	rp[1] = 200
	fmt.Println("13", m, row)
	m.Set(0, 0, 11).Set(2, 2, 22)
	fmt.Println("14", m)
	m[0], m[2] = m[2], m[0]
	rp[2] = 300
	fmt.Println("15", m)
	x := [2]int{1, 2}
	y := vals(x, x)
	y[1][1] = 50
	fmt.Println("16", x, y)
	a1, a2 := two()
	a1[0] = 9
	fmt.Println("17", a1, a2)
	g := getGlobal()
	g[0] = 99
	fmt.Println("18", global, g)
	k := K{"a", "b"}
	mk := map[K]int{k: 1}
	k[0] = "z"
	fmt.Println("19", mk[K{"a", "b"}], mk[k], len(mk))
	for kk := range mk {
		kk[1] = "changed"
	}
	fmt.Println("20", mk)
	root := &Node{id: 1, key: [3]int{1, 2, 3}}
	cp := *root
	cp.key[0] = 9
	root.kids = append(root.kids, &cp, root)
	fmt.Println("21", root.key, root.kids[0].key, root.kids[1].key)
	l := list.New()
	arr := [2]int{1, 2}
	l.PushBack(arr)
	arr[0] = 5
	got := l.Front().Value.([2]int)
	got[1] = 6
	fmt.Println("22", l.Front().Value, arr, got)
	var pool sync.Map
	pool.Store("a", arr)
	arr[0] = 6
	q, _ := pool.Load("a")
	fmt.Println("23", q, arr)
	fs := []func() [2]int{}
	for i := range 3 {
		z := [2]int{i, i}
		fs = append(fs, func() [2]int { z[0]++; return z })
	}
	o1 := fs[1]()
	o1[1] = 70
	fmt.Println("24", o1, fs[1](), fs[2]())
	type W struct {
		in  [2][2]int
		sub struct{ b [2]byte }
	}
	ws := []W{{}, {}}
	w := ws[0]
	w.in[1][1] = 4
	w.sub.b[0] = 5
	ws[1] = w
	w.in[1][1] = 6
	w.sub.b[0] = 7
	fmt.Println("25", ws, w)
	pw := &ws[1]
	*pw = W{}
	fmt.Println("26", ws, ws[0] == ws[1])
	ip := &ws[1].in
	ws[1] = w
	fmt.Println("27", *ip, ip[1][1])
	ws = append(ws[:1], ws...)
	fmt.Println("28", ws, len(ws))
	copy(ws[1:], ws)
	ws[0].in[0][0] = 1
	fmt.Println("29", ws)
	ap := new([2][2]int)
	ap[1] = [2]int{3, 4}
	aq := *ap
	aq[1][0] = 0
	fmt.Println("30", *ap, aq)
	defer func(z [2]int) { fmt.Println("36", z, arr) }(arr)
	arr[0] = 1234
	switch t := any(arr).(type) {
	case [2]int:
		t[0] = 1
		fmt.Println("31", t, arr)
	}
	e1, e2 := any(arr), any(arr)
	arr[1]++
	fmt.Println("32", e1 == e2, e1 == any(arr))
	mx := max(1, len(arr))
	fmt.Println("33", mx, min(2.5, 1))
	clear(ws[:1])
	fmt.Println("34", ws)
	hm := map[string]W{}
	hm["a"] = ws[2]
	ws[2].in[0][0] = 70
	hv := hm["a"]
	hv.in[0][0] = 80
	fmt.Println("35", hm["a"].in, ws[2].in, hv.in)
}
