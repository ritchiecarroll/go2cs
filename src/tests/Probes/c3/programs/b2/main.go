package main

import (
	"fmt"
	"sync"
)

type Node struct {
	val         int
	left, right *Node
	kids        []*Node
}
type Leaf struct{ a, b int }
type L1 struct{ Leaf; c int }
type L2 struct{ *L1; d int }
type L3 struct {
	L2
	arr [2]L1
	mu  sync.Mutex
}
type Num int

func (n *Num) Inc()    { *n++ }
func (n Num) Val() int { return int(n) }
func (l *Leaf) PA() *int { return &l.a }
func (l Leaf) PV() *int  { return &l.a }

type SetGet interface {
	Inc()
	Val() int
}
type Tree struct{ root *Node }

func (t *Tree) Insert(v int) bool {
	pp := &t.root
	for *pp != nil {
		switch {
		case v < (*pp).val:
			pp = &(*pp).left
		case v > (*pp).val:
			pp = &(*pp).right
		default:
			return false
		}
	}
	*pp = &Node{val: v}
	return true
}
func (n *Node) walk(f func(*Node)) {
	if n == nil {
		return
	}
	n.left.walk(f)
	f(n)
	n.right.walk(f)
}
func incAll(ps ...*int) {
	for _, p := range ps {
		*p++
	}
}
func same[T any](a, b *T) bool { return a == b }
func fieldPtr(l *L3) (*int, *int) { return &l.a, &l.arr[1].a }

var gl = L3{L2: L2{L1: &L1{}}}
var gp = &gl.arr[1].c
var gi int
var gpi = &gi

func main() {
	var t Tree
	for _, v := range []int{5, 2, 8, 1, 9, 5} {
		t.Insert(v)
	}
	var out []int
	t.root.walk(func(n *Node) { out = append(out, n.val); n.val *= 2 })
	fmt.Println("01", out, t.root.val, t.root.left.left.val)
	gl.arr[1].c = 5
	*gp++
	fmt.Println("02", gl.arr[1].c, gp == &gl.arr[1].c)
	a1, a2 := fieldPtr(&gl)
	*a1 = 1
	*a2 = 2
	fmt.Println("03", gl.a, gl.L1.Leaf.a, gl.arr, a1 == &gl.L2.L1.a, a1 == gl.PA(), a1 == gl.PV())
	old := gl.L1
	gl.L1 = &L1{Leaf{7, 8}, 9}
	*a1 = 11
	fmt.Println("04", gl.a, old.a, a1 == &gl.a, a1 == &old.a)
	// field ptr after whole-elem store
	gl.arr[1] = L1{Leaf{100, 200}, 300}
	fmt.Println("05", *a2, *gp)
	gl.arr = [2]L1{{c: 1}, {c: 2}}
	fmt.Println("06", *a2, *gp)
	*gp = 3
	fmt.Println("07", gl.arr[1].c)
	// num
	var n Num = 5
	n.Inc()
	pn := &n
	pn.Inc()
	var sg SetGet = pn
	sg.Inc()
	fv, fi := n.Val, n.Inc
	fi()
	fmt.Println("08", n, fv(), sg.Val(), sg == SetGet(&n))
	nums := []Num{1, 2, 3}
	for i := range nums {
		nums[i].Inc()
	}
	pm := &nums[1]
	nums = append(nums, 4)
	pm.Inc()
	nums[1].Inc()
	fmt.Println("09", nums, *pm)
	x, y := 1, 2
	incAll(&x, &x, &y)
	fmt.Println("10", x, y, same(&x, &x), same(&x, &y))
	// pointer in map & struct key
	type key struct {
		p *int
		n string
	}
	mk := map[key]int{{&x, "x"}: 1}
	mk[key{&x, "x"}]++
	mk[key{&y, "x"}]++
	fmt.Println("11", len(mk), mk[key{&x, "x"}])
	mi := map[any]int{&x: 1, &nums[0]: 2, &gl.arr[0]: 3, &gl.arr[0].Leaf: 4, &gl.arr[0].Leaf.a: 5}
	fmt.Println("12", mi[&x], mi[&nums[0]], mi[&gl.arr[0]], mi[&gl.arr[0].Leaf], mi[&gl.arr[0].a], len(mi))
	// p, *p = q, v
	p, q := &x, &y
	p, *p = q, 50
	fmt.Println("13", x, y, p == q)
	arr := []int{0, 1, 2}
	i := 0
	i, arr[i] = 1, 100
	arr[i], i = i+10, 2
	fmt.Println("14", arr, i)
	nd := &Node{val: 1}
	nd.left, nd = nd, &Node{val: 2}
	fmt.Println("15", nd.val, nd.left == nil)
	// list reversal
	type ln struct {
		v int
		n *ln
	}
	var hd *ln
	for i := 0; i < 4; i++ {
		hd = &ln{i, hd}
	}
	var prev *ln
	for hd != nil {
		hd.n, prev, hd = prev, hd, hd.n
	}
	for c := prev; c != nil; c = c.n {
		fmt.Print(c.v, " ")
	}
	fmt.Println("16")
	// triple ptr
	z := 1
	pz := &z
	ppz := &pz
	pppz := &ppz
	***pppz = 5
	w := 9
	**pppz = &w
	fmt.Println("17", z, *pz, **ppz, *pppz == &pz)
	// ptr to slice elem in struct slice of ptr
	hold := struct{ ps []*int }{[]*int{&z, &w}}
	pe := &hold.ps[0]
	*pe = &w
	**pe = 77
	fmt.Println("18", w, z, *hold.ps[0], hold.ps[0] == hold.ps[1])
	// ptr to map value copies, func values
	fm := map[string]func(){}
	cnt := 0
	fm["a"] = func() { cnt++ }
	fm["a"]()
	fm["a"]()
	pc := &cnt
	*pc *= 10
	fmt.Println("19", cnt)
	// pointer to iface
	var ia any = 1
	pia := &ia
	*pia = "s"
	pib := &pia
	**pib = 2.5
	fmt.Println("20", ia, *pia)
	// ptr to embedded in copy
	l3 := L2{&L1{Leaf{1, 2}, 3}, 4}
	l4 := l3
	pl := &l4.a
	*pl = 10
	pd := &l4.d
	*pd = 40
	fmt.Println("21", l3.a, l3.d, l4.d, pl == &l3.a)
	leaf := l3.Leaf
	leaf.a = 0
	l3.Leaf = Leaf{5, 6}
	fmt.Println("22", l3.a, l4.b, *pl, leaf)
	// struct with ptr to self elem
	type sl struct {
		buf [4]int
		cur []int
	}
	s1 := sl{}
	s1.cur = s1.buf[:0]
	s1.cur = append(s1.cur, 1, 2)
	s2 := s1
	s2.cur = append(s2.cur, 3)
	s2.buf[0] = 100
	fmt.Println("23", s1, s2)
	// closures over loop & ptr param
	func(p *int, pp **int) { *pp = p; p = nil }(&z, &pz)
	*pz = 6
	fmt.Println("24", z, pz == &z)
	nn := new(int)
	*nn += 3
	nb := new([3]int)
	nb[1] = *nn
	ns := new([]int)
	*ns = append(*ns, 1)
	nm := new(map[string]int)
	fmt.Println("25", *nb, *ns, *nm == nil, new(int) == new(int))
	var np *L3
	func() {
		defer func() { fmt.Println("26", recover()) }()
		_ = &np.arr[1]
		fmt.Println("unreached")
	}()
	func() {
		defer func() { fmt.Println("27", recover()) }()
		var na *[4]int
		fmt.Print(len(na), " ")
		for i := range na {
			fmt.Print(i)
		}
		_ = na[:]
		fmt.Println("unreached", na[1])
	}()
	mv := (*Num).Inc
	mv(&nums[2])
	mm := Num.Val
	fmt.Println("28", mm(nums[2]))
	fs := []func(){nums[0].Inc, (&nums[0]).Inc}
	nums2 := nums
	nums = append([]Num(nil), nums...)
	for _, f := range fs {
		f()
	}
	fmt.Println("29", nums[0], nums2[0])
	var once L1
	pOnce := &once
	once = L1{c: 4}
	pOnce.Leaf = Leaf{a: 1}
	cp := *pOnce
	*pOnce = L1{}
	fmt.Println("30", cp, once)
	sw := []*Leaf{{1, 2}, {3, 4}}
	*sw[0], *sw[1] = *sw[1], *sw[0]
	fmt.Println("31", *sw[0], *sw[1])
	sw[0].a, sw[0].b = sw[0].b, sw[0].a
	fmt.Println("32", *sw[0])
	xs := []Leaf{{1, 2}, {3, 4}}
	for i := range xs {
		p := &xs[i]
		p.a, xs[i].b = xs[i].b, p.a
	}
	fmt.Println("33", xs)
	lastp := &xs[len(xs)-1]
	xs = xs[:1]
	xs = append(xs, Leaf{9, 9})
	fmt.Println("34", *lastp, lastp == &xs[1])
	clear(xs)
	fmt.Println("35", *lastp)
}
