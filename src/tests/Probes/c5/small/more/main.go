package main

import "fmt"

type N struct {
	v          int
	prev, next *N
	kids       []*N
	arr        [4]int
	tag        string
}
type L struct{ head, tail *N }

func (l *L) at(i int) *N {
	n := l.head
	for ; i > 0; i-- {
		n = n.next
	}
	return n
}
func (l *L) len() int {
	c := 0
	for n := l.head; n != nil; n = n.next {
		c++
	}
	return c
}

// real method names used as targets of a multiple assignment
func (l *L) push(v int) {
	n := &N{v: v}
	if l.head == nil {
		l.head, l.tail = n, n
		return
	}
	n.prev, l.tail.next, l.tail = l.tail, n, n
}
func (l *L) drop() (v int) {
	v, l.head = l.head.v, l.head.next
	if l.head != nil {
		l.head.prev = nil
	}
	return
}

type reg struct {
	vals []int
	n    int
}

func (r *reg) next() int { r.n++; return r.n - 1 }
func (r *reg) size() int { return len(r.vals) }
func (r *reg) get(i int) *int {
	return &r.vals[i]
}

func try(f func()) {
	defer func() { r := recover(); fmt.Print(r != nil, " ") }()
	f()
}

func G2[T comparable](s []T, z T, f func() T) (T, int) {
	cur := s[0]
	cmp := func() int {
		if cur == z {
			return 1
		}
		return 0
	}
	cur, was := f(), cmp()
	return cur, was
}

func retPtr() (p *N, err error) {
	defer func() { p.v++ }()
	mk := func() int { return p.v }
	p = &N{v: 10}
	p, old := &N{v: 20}, mk()
	p.kids, p.tag = append(p.kids, &N{v: old}), fmt.Sprint(old)
	return p, nil
}

func many() {
	a, b, c := 1, 2, 3
	rot := func() int { a, b, c = b, c, a; return a }
	a, x, b, y, c, z := rot(), rot(), 100, rot(), 200, rot()
	fmt.Println(a, x, b, y, c, z)
	var k uint8 = 250
	inc := func() uint8 { k += 3; return k }
	k, k2, k3, k4, k5, k6, k7, k8, k9 := inc(), inc(), inc(), inc(), inc(), inc(), inc(), inc(), inc()
	fmt.Println(k, k2, k3, k4, k5, k6, k7, k8, k9)
}

func main() {
	l := &L{}
	for i := 1; i < 6; i++ {
		l.push(i * i)
	}
	fmt.Println(l.len(), l.drop(), l.at(2).v)
	l.at(0).v, l.at(1).v = 70, 80
	fmt.Println(l.at(0).v, l.at(1).v)
	tail := &N{v: 5}
	l.head.next, l.at(1).v = tail, 81 // l.at(1) is the old second node
	fmt.Println(l.at(1).v, tail.v)

	r := &reg{vals: make([]int, 6)}
	r.vals[r.next()], r.vals[r.next()], r.vals[r.next()] = 11, 22, 33
	fmt.Println(r.vals)
	r.vals[3], r.vals[r.vals[3]] = 4, 44
	fmt.Println(r.vals)
	*r.get(0), *r.get(1) = 5, 6
	fmt.Println(r.vals)
	r.vals[5], r.vals[r.size()-1] = 1, 2
	fmt.Println(r.vals)
	grow := func() int { r.vals = append(r.vals, 0, 0); return len(r.vals) - 1 }
	r.vals[0], r.vals[grow()] = 900, 901
	fmt.Println(r.vals)

	m := map[string][]int{"a": {1, 2}}
	try(func() { m["a"][0], m["zz"][0] = 9, 9 })
	fmt.Println(m)
	mp := map[string]*N{"a": {v: 1}}
	try(func() { mp["a"].v, mp["zz"].v = 9, 9 })
	fmt.Println(mp["a"].v)
	n := &N{v: 1}
	try(func() { n.v, n.next.v = 9, 9 })
	fmt.Println(n.v)
	try(func() { n.v, n.next.next.v = 8, 9 })
	fmt.Println(n.v)
	try(func() { n.v, n.kids[0].v = 7, 9 })
	fmt.Println(n.v)
	var pa *[4]int
	try(func() { n.v, pa[1] = 6, 9 })
	fmt.Println(n.v)
	idx := []int{9}
	xs := []int{1, 2, 3}
	try(func() { xs[0], xs[idx[0]] = 5, 5 })
	fmt.Println(xs)
	try(func() { xs[0], xs[idx[1]] = 6, 5 })
	fmt.Println(xs)
	i := 1
	xs[i], i, xs[i] = 40, 2, 41
	fmt.Println(xs, i)
	fmt.Println(G2([]string{"q"}, "q", func() string { return "w" }))
	p, err := retPtr()
	fmt.Println(p.v, p.tag, p.kids[0].v, err)
	many()
	for i := range 3 {
		s := fmt.Sprint(i)
		add := func() string { s += "-"; return s }
		s, t := add(), add()
		var got []string
		func() { s, u := s+"in", add(); got = append(got, s, u) }()
		fmt.Println(s, t, got)
	}
	var c128 complex128 = 1
	fc := func() complex128 { c128 *= 2i; return c128 }
	c128, cc := 3, fc()
	fmt.Println(c128, cc)
	ch := make(chan string, 2)
	st := "s0"
	ch <- "r1"
	rs := &st
	st, v, w := "s1", <-ch, *rs
	fmt.Println(st, v, w)
	outer := 1
	var fnn func(int) int
	fnn = func(d int) int {
		if d == 0 {
			return outer
		}
		outer, inner := d, fnn(d-1)
		return outer*10 + inner
	}
	fmt.Println(fnn(3), outer)
	outer, res := fnn(1), fnn(2)
	fmt.Println(outer, res)
}
