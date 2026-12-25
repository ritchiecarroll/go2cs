package main

import "fmt"

type E struct {
	x int
	F [3]int
	S []int
	M map[string]int
	P *E
}

func (e *E) Inc()      { e.x++; e.F[0]++ }
func (e *E) Set(v int) { e.x = v }
func (e E) Get() int   { return e.x }

type Incer interface{ Inc() }

type D []E
type DI []int
type DA [4]int
type DAE [4]E
type DM map[string]int
type DME map[string]*E
type DB []byte

// slices of structs, core type []E
func s1[S ~[]E](s S) {
	for i := range s {
		p := &s[i]
		p.x = i + 10
		p.F[1] = i
	}
	q := &s[1].F[2]
	*q = 7
	s[0].Set(99)
	s[1].x++
	s[1].F[1] += 5
	s[1].F[0]--
	f := s[2].Set
	f(55)
	func() { defer s[0].Inc(); defer s[0].Set(3) }()
	c := func() { p := &s[2]; p.F[0] = 44 }
	c()
	r := &s[2].P
	*r = &s[0]
	s[2].P.x = 1000
	m := &s[1].M
	*m = map[string]int{"a": 1}
	s[1].M["b"] = 2
	var in Incer = &s[1]
	in.Inc()
	s[1].S = append(s[1].S, 1, 2, 3)
	s[1].S[1] = 20
	h := (*E).Inc
	h(&s[2])
	fa := s[2].F[:]
	fa[1] = 66
	s[2].F, s[0].F = s[0].F, s[2].F
	go func() {}()
}

func show(s []E) {
	for _, e := range s {
		fmt.Print(e.x, e.F, e.S, e.M, e.P != nil, " ")
	}
	fmt.Println()
}

// generic elements
func s2[S ~[]T, T any](s S, a, b T) {
	copy(s[1:], s)
	fmt.Println(s)
	s[0] = a
	copy(s[2:], []T{b, b})
	fmt.Println(s)
	t := append(s[:1], a, b)
	fmt.Println(s, t, len(t), cap(t) == cap(s))
	t = append(s[:1:1], a, a, a)
	t[0] = b
	fmt.Println(s, t)
	s[0], s[1] = s[1], s[0]
	fmt.Println(s)
	for i, v := range s {
		s[len(s)-1-i] = v
	}
	fmt.Println(s)
	clear(s[1:2])
	fmt.Println(s)
	u := s[1:3]
	u[0] = a
	v := u[:3]
	v[2] = b
	fmt.Println(s, len(u), cap(u) == cap(s)-1)
	fn := func(x T) { s[0] = x }
	fn(b)
	defer func() { s[1] = b }()
	ps := []*T{&s[0], &s[1]}
	*ps[0], *ps[1] = *ps[1], *ps[0]
	fmt.Println(s, s == nil)
}

func num[S ~[]T, T ~int | ~float64](s S) (r T) {
	s[0]++
	s[1] += 5
	s[2] *= s[1]
	s[3]--
	for i := range s {
		p := &s[i]
		*p += T(i)
		func() { defer func(q *T) { *q *= 2 }(p) }()
	}
	for _, v := range s {
		r += v
	}
	return
}

// two levels
func two[S ~[]T, T ~[]U, U any](s S, v U) {
	s[1][0] = v
	s[0] = append(s[0], v)
	s[0][0] = v
	p := &s[1][1]
	*p = v
	copy(s[2], s[1])
	s[2] = s[2][:1]
	q := &s[2]
	*q = append(*q, v, v)
	x := s[2]
	x[0] = v
}

// arrays behind a constraint
func a1[A ~[4]T, T any](a A, v T) A {
	p := &a[1]
	*p = v
	a[0] = v
	for i := range a {
		if i == 3 {
			q := &a[i]
			*q = v
		}
	}
	return a
}

func a2[A ~[4]T, T any](a *A, v T) {
	p := &(*a)[1]
	*p = v
	(*a)[0] = v
	s := (*a)[2:]
	s[0] = v
	func() { defer func(q *T) { *q = v }(&(*a)[3]) }()
}

func a3[P ~*[4]T, T any](a P, v T) {
	p := &a[1]
	*p = v
	a[0] = v
	s := a[2:]
	s[0] = v
	c := func() { q := &a[3]; *q = v }
	c()
	for i := range a {
		_ = i
	}
}

func a4[P ~*[4]E](a P) {
	a[1].x++
	a[1].Inc()
	p := &a[2].F[1]
	*p = 8
	q := &a[3]
	q.Set(9)
	for i := range a {
		a[i].F[2] = i
	}
	f := a[0].Inc
	f()
	defer a[0].Set(77)
}

func a5[A ~[4]E](a A) A {
	a[1].x++
	a[1].Inc()
	p := &a[2].F[1]
	*p = 8
	for i := range a {
		q := &a[i]
		q.Set(9 + i)
	}
	f := a[0].Inc
	f()
	return a
}

// maps
func m1[M ~map[K]V, K comparable, V any](m M, k K, v V) {
	m[k] = v
	c := func() { delete(m, k) }
	defer c()
	fmt.Println(len(m), m)
}

func m2[M ~map[string]*E](m M) {
	m["a"].x = 5
	m["a"].Inc()
	p := &m["a"].F[1]
	*p = 6
	m["a"].F[2]++
	q := &m["a"].x
	*q += 100
}

func m3[M ~map[string]V, V ~int](m M) {
	m["a"]++
	m["b"] += 7
	m["c"] |= 3
	for k := range m {
		m[k] *= 2
	}
}

func m4[M ~map[string]S, S ~[]T, T any](m M, v T) {
	m["a"] = append(m["a"], v)
	m["a"][0] = v
	p := &m["a"][1]
	*p = v
	copy(m["a"][1:], m["a"])
}

func b1[S ~[]byte](s S) int {
	n := copy(s, "xyz")
	n += copy(s[3:], "qq")
	p := &s[1]
	*p = 'Y'
	s = append(s[:2], "tail"...)
	fmt.Println(string(s), len(s))
	return n
}

type box[S ~[]T, T any] struct {
	s   S
	arr [2]S
}

func (b *box[S, T]) put(i int, v T) {
	p := &b.s[i]
	*p = v
	b.arr[0] = b.s
	q := &b.arr[0][i+1]
	*q = v
	b.arr[1] = b.arr[0][1:]
	b.arr[1][1] = v
}

func ret[S ~[]T, T any](s S) (S, *T, func(T)) { return s[1:], &s[1], func(v T) { s[1] = v } }

func main() {
	e := make([]E, 3)
	s1(e)
	show(e)
	d := make(D, 3)
	s1(d)
	show(d)
	i := []int{1, 2, 3, 4, 5}
	s2(i, 70, 80)
	fmt.Println(i)
	j := DI{1, 2, 3, 4, 5}
	s2(j, 70, 80)
	fmt.Println(j)
	st := []string{"a", "b", "c", "d"}
	s2(st, "x", "y")
	fmt.Println(st)
	fmt.Println(num(i), i, num(j), j, num([]float64{1, 2, 3, 4}))
	t := [][]int{{1, 2}, {3, 4}, {5, 6}}
	two(t, 9)
	fmt.Println(t)
	t2 := []DI{{1, 2}, {3, 4}, {5, 6}}
	two(t2, 9)
	fmt.Println(t2)
	a := [4]int{1, 2, 3, 4}
	da := DA{1, 2, 3, 4}
	fmt.Println(a1(a, 9), a, a1(da, 9), da)
	a2(&a, 5)
	a2(&da, 5)
	fmt.Println(a, da)
	a3(&a, 6)
	fmt.Println(a)
	var ae [4]E
	var de DAE
	a4(&ae)
	show(ae[:])
	show(ptr(a5(ae))[:])
	x := a5(de)
	show(x[:])
	show(de[:])
	m := map[string]int{"z": 1}
	m1(m, "k", 2)
	m1(DM(m), "z", 3)
	fmt.Println(m)
	me := map[string]*E{"a": {}}
	m2(me)
	m2(DME(me))
	fmt.Println(me["a"].x, me["a"].F)
	mi := DM{"a": 1}
	m3(mi)
	m3(map[string]int(mi))
	fmt.Println(mi)
	ms := map[string][]int{"a": {1, 2, 3}}
	m4(ms, 8)
	fmt.Println(ms)
	md := map[string]DI{"a": {1, 2, 3}}
	m4(md, 8)
	fmt.Println(md)
	b := []byte("0123456789")
	fmt.Println(b1(b), string(b))
	db := DB("0123456789")
	fmt.Println(b1(db), string(db))
	bx := &box[DI, int]{s: DI{0, 0, 0, 0, 0}}
	bx.put(1, 4)
	fmt.Println(bx.s, bx.arr)
	r, p, f := ret(j)
	*p = -1
	fmt.Println(j, r)
	f(-2)
	fmt.Println(j, r, *p)
}

func ptr[T any](v T) *T { return &v }
