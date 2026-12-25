package main

import "fmt"

type In struct {
	x, y int
	arr  [3]int
}
type Mid struct {
	In
	n In
	p *In
}
type T struct {
	Mid
	s  []In
	m  map[string]*In
	nx *T
}

func (i In) Sum() int   { return i.x + i.y }
func (i *In) Inc()      { i.x++ }
func (i *In) Self() *In { return i }
func (m *Mid) Get() *int { return &m.n.arr[1] }

type I interface{ Inc() }
type S interface{ Sum() int }

func swap(a, b *int) { *a, *b = *b, *a }
func newP() *In        { v := In{x: 1}; p := &v; v.x = 2; return p }
func setpp(pp **In)    { *pp = &In{x: 77} }

func main() {
	var t T
	p1, p2 := &t.In.x, &t.x
	fmt.Println("01", p1 == p2, &t.In == t.Self(), &t.n == &t.Mid.n)
	pf := &t.n.arr[1]
	fmt.Println("02", pf == t.Get(), pf == &t.n.arr[1], pf == &t.n.arr[0])
	m := map[*int]string{&t.x: "x", &t.y: "y", &t.n.x: "nx"}
	fmt.Println("03", m[&t.In.x], m[&t.Mid.In.y], m[&t.Mid.n.x], len(m))
	s := []In{{x: 1}, {x: 2}, {x: 3}}
	mp := map[*In]int{&s[0]: 0, &s[1]: 1}
	mp[&s[1:][0]] = 10
	fmt.Println("04", mp[&s[0]], mp[&s[1]], len(mp), &s[1] == &s[1:][0], &s[1].x == &s[1:2][0].x)
	// *p = v with field pointers outstanding
	fx := &t.n.x
	fa := &t.n.arr[2]
	sl := t.n.arr[:]
	pn := &t.n
	*pn = In{5, 6, [3]int{7, 8, 9}}
	fmt.Println("05", *fx, *fa, sl)
	*fx = 50
	*fa = 90
	sl[0] = 70
	fmt.Println("06", t.n)
	t = T{Mid: Mid{n: In{x: 1, arr: [3]int{1, 1, 1}}}}
	fmt.Println("07", *fx, *fa, sl, *pn)
	*fx = 2
	sl[1] = 3
	fmt.Println("08", t.n)
	// slice elem pointers and append
	e0 := &s[0]
	ex := &s[0].x
	s = append(s, In{x: 4})
	s[0].x = 100
	fmt.Println("09", e0.x, *ex, s[0].x, e0 == &s[0])
	e1 := &s[1]
	s[1] = In{x: 200}
	fmt.Println("10", e1.x)
	s[0], s[1] = s[1], s[0]
	fmt.Println("11", e1.x, s[0].x)
	// pointers to pointers
	a, b := 1, 2
	pa, pb := &a, &b
	ppa := &pa
	*ppa = pb
	**ppa = 20
	fmt.Println("12", a, b, *pa, pa == pb, ppa == &pa)
	swap(pa, &a)
	fmt.Println("13", a, b)
	ip := newP()
	pp := &ip
	old := ip
	setpp(pp)
	fmt.Println("14", ip.x, old.x, (*pp).x, *pp == ip, *pp == old)
	setpp(&t.p)
	setpp(&t.Mid.p)
	fmt.Println("15", t.p.x)
	// method values
	v := In{x: 1, y: 1}
	f := v.Sum
	g := v.Inc
	h := (&v).Sum
	v.x = 10
	g()
	fmt.Println("16", f(), h(), v.x, In.Sum(v), (*In).Sum(&v))
	k := (*In).Inc
	k(&v)
	var ifc I = &v
	ifc.Inc()
	gi := ifc.Inc
	gi()
	var sm S = v
	v.x = 0
	fmt.Println("17", v.x, sm.Sum(), sm.(In).x)
	var sm2 S = &v
	v.x = 5
	fmt.Println("18", sm2.Sum(), sm2 == S(&v), sm == S(v))
	// embedded ptr method
	t.Inc()
	t.Mid.Inc()
	ti := t.Inc
	ti()
	fmt.Println("19", t.x, t.In.x)
	var ii I = &t
	ii.Inc()
	fmt.Println("20", t.x, ii == I(&t))
	// arrays
	arr := [3]In{}
	pe := &arr[1]
	pe.x = 5
	arr2 := arr
	pe.x = 6
	fmt.Println("21", arr[1].x, arr2[1].x, pe == &arr[1], pe == &arr2[1])
	arr = [3]In{{x: 1}, {x: 2}, {x: 3}}
	fmt.Println("22", pe.x)
	parr := &arr
	*parr = arr2
	fmt.Println("23", pe.x, parr == &arr, &parr[1] == pe)
	pe.x = 9
	fmt.Println("24", arr[1].x, arr2[1].x)
	// loopvar per-iter
	var ps []*int
	for i := 0; i < 3; i++ {
		ps = append(ps, &i)
		i := i * 10
		ps = append(ps, &i)
	}
	for _, p := range ps {
		fmt.Print(*p, " ")
	}
	fmt.Println("25")
	var fsx []func() int
	for i := 0; i < 4; i++ {
		fsx = append(fsx, func() int { i++; return i })
		i++
	}
	for _, f := range fsx {
		fmt.Print(f(), f(), " ")
	}
	fmt.Println("26")
	ps = nil
	for _, e := range arr {
		ps = append(ps, &e.x)
	}
	fmt.Println("27", *ps[0], *ps[1], *ps[2])
	// zero ptr conv
	var np *In
	fmt.Println("28", np == nil, np.Self() == nil, any(np) == nil, any(np) == any((*In)(nil)))
	// linked list w/ ptr-ptr
	type node struct {
		v    int
		next *node
	}
	var head *node
	tail := &head
	for i := 0; i < 4; i++ {
		*tail = &node{v: i}
		tail = &(*tail).next
	}
	for pp := &head; *pp != nil; {
		if (*pp).v%2 == 0 {
			*pp = (*pp).next
		} else {
			pp = &(*pp).next
		}
	}
	for n := head; n != nil; n = n.next {
		fmt.Print(n.v, " ")
	}
	fmt.Println("29")
	// closures captured ptr
	c := 0
	pc := &c
	inc := func() { c++ }
	inc()
	*pc += 5
	inc()
	fmt.Println("30", c, *pc)
	// deref copy
	cp := *pn
	cp.arr[0] = -1
	cp.x = -1
	fmt.Println("31", pn.arr, pn.x, cp.arr)
	pq := &*pn
	fmt.Println("32", pq == pn, &(*pn).x == &pn.x)
	pz := &struct{ a [2]int }{}
	pz1 := &pz.a
	pz1[1] = 4
	*pz = struct{ a [2]int }{[2]int{8, 9}}
	fmt.Println("33", *pz1, pz.a)
	type W struct{ sl []int }
	w := &W{[]int{1, 2}}
	psl := &w.sl
	*psl = append(*psl, 3)
	(*psl)[0] = 10
	fmt.Println("34", w.sl, len(*psl), psl == &w.sl)
	mm := map[string]In{"a": {x: 1}}
	mv := mm["a"]
	pmv := &mv
	pmv.x = 2
	fmt.Println("35", mm["a"].x, mv.x)
	var ar2 [2][2]int
	pi := &ar2[1]
	pj := &ar2[1][0]
	*pi = [2]int{3, 4}
	fmt.Println("36", *pj, pj == &pi[0], pi == &ar2[1])
	ar2 = [2][2]int{{5, 6}, {7, 8}}
	fmt.Println("37", *pj, *pi)
	defer func(p *int) { fmt.Println("38", *p) }(&c)
	defer fmt.Println("39", c)
	c = 99
}
