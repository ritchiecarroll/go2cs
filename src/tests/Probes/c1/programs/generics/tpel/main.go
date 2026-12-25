package main

import "fmt"

type P struct{ X, Y int }

func (p *P) Inc() { p.X++ }

type S []int

type SP []P

type A [5]int

func elem[S ~[]E, E any](s S, v E) { p := &s[2]; *p = v }

func elemU[S ~[]E, E any](s S, i uint8, v E) *E { p := &s[i]; *p = v; return p }

func arg[S ~[]E, E any](s S, v E) { set(&s[0], v); set(&s[1:][0], v) }

func set[E any](p *E, v E) { *p = v }

func same[S ~[]E, E any](s S) bool { return &s[0] == &s[0] && &s[0] != &s[1] }

func intElem[S ~[]int](s S) { p := &s[1]; *p += 5; q := &s[1]; *q *= 2 }

func ptrs[S ~[]E, E any](s S) (r []*E) {
	for i := range s {
		r = append(r, &s[i])
	}
	return
}

func field[S ~[]P](s S) {
	p := &s[1].Y
	*p = 42
	s[0].Inc()
	q := &s[2]
	q.X = 9
	q.Inc()
	f := s[1].Inc
	f()
}

type Q struct {
	P
	Arr [2]int
	In  struct{ Z []int }
}

func deep[S ~[]Q](s S) {
	p, q, r := &s[0].Arr[1], &s[1].P.X, &s[1].In.Z
	*p, *q, *r = 5, 6, append(*r, 7)
	s[1].Inc()
	func() { defer s[0].Inc(); defer s[0].P.Inc() }()
	t := s[:1]
	u := &t[0].In
	u.Z = []int{8}
	for i := range s {
		e := &s[i]
		e.Y = i + 50
		e.Arr[0]--
	}
}

func rows[S ~[]B, B ~[3]int](s S) {
	p := &s[1][2]
	*p = 9
	q := &s[0]
	(*q)[1] = 8
	r := s[1][:2]
	r[0] = 7
}

func nested[S ~[]T, T ~[]E, E any](s S, v E) { p := &s[1][0]; *p = v; q := &s[0]; *q = (*q)[:1] }

func pp[S ~[]E, E any](s *S, v E) { p := &(*s)[1]; *p = v }

type holder[S ~[]E, E any] struct{ s S }

func (h *holder[S, E]) at(i int) *E { return &h.s[i] }

func (h holder[S, E]) last() *E { return &h.s[len(h.s)-1] }

func pan[S ~[]E, E any](s S) (r any) {
	defer func() { r = recover() }()
	i := 9
	return &s[i]
}

func clos[S ~[]E, E any](s S, v E) { func() { *&s[3] = v }(); defer func(p *E) { *p = v }(&s[4]) }

func arr3[A ~[5]E, E any](p *A, v E) []E { s := (*p)[1:3:4]; s[0] = v; return s }

func arr2[A ~[5]E, E any](p *A, v E) []E { s := (*p)[1:3]; s[0] = v; return s }

func arrL[A ~[5]E, E any](a A, v E) (A, []E) {
	s := a[:]
	s[0] = v
	t := a[1:3:3]
	t[0] = v
	u := a[3:]
	u[0] = v
	w := a[:2:2]
	w = append(w, v)
	return a, w
}

func arrE[A ~[5]E, E any](p *A, v E) { q := &(*p)[2]; *q = v }

func main() {
	b := []int{1, 2, 3, 4, 5}
	elem(b, 30)
	elem(S(b), 31)
	fmt.Println(b)
	p := elemU(S(b), 1, 20)
	*p++
	fmt.Println(b)
	arg(S(b), 7)
	fmt.Println(b, same(S(b)), same(b))
	intElem(S(b))
	fmt.Println(b)
	for i, q := range ptrs(S(b)) {
		*q = i
	}
	fmt.Println(b)
	c := []P{{1, 2}, {3, 4}, {5, 6}}
	field(SP(c))
	fmt.Println(c)
	field(c)
	fmt.Println(c)
	d := make([]Q, 2)
	deep(d)
	fmt.Println(d)
	g := make([][3]int, 2)
	rows(g)
	fmt.Println(g)
	n := [][]int{{1, 2}, {3, 4}}
	nested(n, 9)
	fmt.Println(n)
	sb := S(b)
	pp(&sb, 77)
	fmt.Println(b)
	h := holder[S, int]{sb}
	*h.at(0) = 100
	*h.last() = 500
	fmt.Println(b)
	fmt.Println(pan(sb), pan([]string{"a"}))
	clos(sb, 88)
	fmt.Println(b)
	str := []string{"a", "b", "c"}
	elem(str, "z")
	fmt.Println(str)
	a := A{1, 2, 3, 4, 5}
	r := arr3(&a, 60)
	fmt.Println(a, r, cap(r))
	r = arr2(&a, 61)
	fmt.Println(a, r, cap(r))
	x, w := arrL(a, 62)
	fmt.Println(a, x, w)
	arrE(&a, 63)
	fmt.Println(a)
}
