package main

import "fmt"

type Num interface{ ~int | ~float64 }
type Vec[T Num] struct{ d []T }
type Mat2[T Num] struct{ m [2][2]T }
type Set[K comparable] map[K]struct{}
type List[T any] struct {
	head *node[T]
	n    int
}
type node[T any] struct {
	v    T
	next *node[T]
}
type V2 struct{ x, y int }
type A3 [3]int

func (v Vec[T]) Map(f func(T) T) Vec[T] {
	r := Vec[T]{make([]T, len(v.d))}
	for i, x := range v.d {
		r.d[i] = f(x)
	}
	return r
}
func (m Mat2[T]) T() Mat2[T]           { m.m[0][1], m.m[1][0] = m.m[1][0], m.m[0][1]; return m }
func (m *Mat2[T]) Row(i int) *[2]T     { return &m.m[i] }
func (s Set[K]) Add(k K) bool          { _, ok := s[k]; s[k] = struct{}{}; return !ok }
func (l *List[T]) Push(v T)            { l.head = &node[T]{v, l.head}; l.n++ }
func (l *List[T]) All() func(func(T) bool) {
	return func(y func(T) bool) {
		for n := l.head; n != nil; n = n.next {
			if !y(n.v) {
				return
			}
		}
	}
}
func (l *List[T]) Top() *T             { return &l.head.v }
func Filter[S ~[]E, E any](s S, f func(E) bool) S {
	r := s[:0]
	for _, e := range s {
		if f(e) {
			r = append(r, e)
		}
	}
	return r
}
func Reduce[T, A any](s []T, a A, f func(A, T) A) A {
	for _, x := range s {
		a = f(a, x)
	}
	return a
}
func Swap2[T any](s []T, i, j int)       { s[i], s[j] = s[j], s[i] }
func PSet[T any](p *T, v T)              { *p = v }
func Old[T any](p *T, v T) T             { o := *p; *p = v; return o }
func Max[T Num](a, b T) T                { if a > b { return a }; return b }
func Keys[M ~map[K]V, K comparable, V any](m M) int { return len(m) }
func Grow[T any](p *[]T, v T)            { *p = append(*p, v) }
func Copy[T any](s []T) []T              { return append([]T(nil), s...) }
func Arr3[T any](a [3]T) [3]T            { a[0], a[2] = a[2], a[0]; return a }
func PArr[T any](a *[3]T) []T            { return a[:] }
func Update[K comparable, V any](m map[K]V, k K, f func(V) V) { m[k] = f(m[k]) }
func Chan[T any](vs ...T) <-chan T       { c := make(chan T, len(vs)); for _, v := range vs { c <- v }; close(c); return c }
func Is[T any](x any) bool               { _, ok := x.(T); return ok }

func main() {
	v := Vec[int]{[]int{1, 2}}
	w := v.Map(func(i int) int { return i * 2 })
	fmt.Println("01", v, w)
	m := Mat2[int]{[2][2]int{{1, 2}, {3, 4}}}
	t := m.T()
	m.Row(0)[0] = 9
	fmt.Println("02", m, t, m == t)
	s := Set[[2]int]{}
	k := [2]int{1, 1}
	fmt.Println("03", s.Add(k), s.Add(k), len(s))
	k[0] = 2
	fmt.Println("04", s.Add(k), len(s))
	var l List[[2]int]
	l.Push(k)
	k[0] = 3
	l.Push(k)
	k[0] = 4
	l.Top()[1] = 50
	for x := range l.All() {
		x[0] = -1
		fmt.Print(x, " ")
	}
	for x := range l.All() {
		fmt.Print(x, " ")
	}
	fmt.Println("05", k)
	fs := [][2]int{{1, 0}, {2, 0}, {3, 0}, {4, 0}}
	ev := Filter(fs, func(a [2]int) bool { return a[0]%2 == 0 })
	ev[0][1] = 8
	fmt.Println("06", fs, ev)
	r := Reduce(fs, [2]int{}, func(a, x [2]int) [2]int { a[0] += x[0]; a[1] += x[1]; return a })
	fmt.Println("07", r)
	Swap2(fs, 0, 3)
	fs[0][0] = 40
	fmt.Println("08", fs)
	a := A3{1, 2, 3}
	b := a
	PSet(&a, A3{7, 8, 9})
	o := Old(&a, b)
	o[0] = 0
	b[0] = 100
	fmt.Println("09", a, b, o)
	fmt.Println("10", Max(1, 2), Max(1.5, 0.5), Keys(s))
	var g [][2]int
	Grow(&g, k)
	k[0] = 5
	Grow(&g, k)
	gc := Copy(g)
	gc[0][0] = 6
	fmt.Println("11", g, gc)
	x := [3]int{1, 2, 3}
	y := Arr3(x)
	z := PArr(&x)
	z[1] = 20
	fmt.Println("12", x, y, z)
	um := map[string][2]int{"a": {1, 1}}
	Update(um, "a", func(v [2]int) [2]int { v[1]++; return v })
	fmt.Println("13", um)
	for v := range Chan([2]int{1}, [2]int{2}) {
		v[1]++
		fmt.Print(v, " ")
	}
	fmt.Println("14")
	fmt.Println("15", Is[int](1), Is[string](1), Is[V2](V2{}), Is[A3]([3]int{}), Is[error](nil), Is[*V2](&V2{}))
	vs := []V2{{1, 2}, {3, 4}}
	pv := &vs[1]
	Swap2(vs, 0, 1)
	pv.x = 10
	fmt.Println("16", vs)
	PSet(pv, V2{5, 5})
	fmt.Println("17", vs, Old(&vs[0], V2{}), vs)
	st := struct{ m Mat2[float64] }{}
	st.m.m[1][1] = 1.5
	st2 := st
	st2.m.Row(1)[1]++
	fmt.Println("18", st, st2)
	var ps []*[2]int
	Grow(&ps, &g[0])
	*ps[0] = [2]int{11, 12}
	fmt.Println("19", g, *ps[0])
	nn := &node[string]{v: "a"}
	nn.next = &node[string]{"b", nil}
	cp := *nn
	cp.next.v = "c"
	cp.v = "z"
	fmt.Println("20", nn.v, nn.next.v, cp.v)
}
