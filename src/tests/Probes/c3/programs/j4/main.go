package main

import "fmt"

type Cell struct {
	v  [2]int
	ok bool
}

func f(c Cell) Cell    { c.v[0]++; return c }
func g(c *Cell) Cell   { return *c }
func h(cs ...Cell)     { cs[0].v[0] = 1000 }
func opt(c Cell) func() Cell { return func() Cell { return c } }

type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(t T) { s.items = append(s.items, t) }
func (s *Stack[T]) Pop() (T, bool) {
	t := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return t, true
}
func (s *Stack[T]) Peek() *T { return &s.items[len(s.items)-1] }

func Map[T, U any](s []T, f func(T) U) []U {
	r := make([]U, 0, len(s))
	for _, v := range s {
		r = append(r, f(v))
	}
	return r
}
func Ptr[T any](t T) *T { return &t }
func Zero[T any]() T    { var z T; return z }
func Pair[T any](t T) (T, T) { return t, t }
func Eq[T comparable](a, b T) bool { return a == b }

type Opt[T any] struct {
	v  T
	ok bool
}

func Some[T any](v T) Opt[T] { return Opt[T]{v, true} }
func (o Opt[T]) Or(d T) T {
	if o.ok {
		return o.v
	}
	return d
}

func main() {
	c := Cell{v: [2]int{1, 2}}
	d := f(c)
	e := g(&d)
	e.v[1] = 9
	fmt.Println("01", c, d, e)
	h(c, d)
	fmt.Println("02", c)
	cs := []Cell{c}
	h(cs...)
	fmt.Println("03", cs, c)
	o := opt(c)
	c.v[0] = 50
	r := o()
	r.v[0] = 60
	fmt.Println("04", o(), c, r)
	var s Stack[[2]int]
	a := [2]int{1, 2}
	s.Push(a)
	a[0] = 9
	s.Push(a)
	s.Peek()[1] = 7
	p, _ := s.Pop()
	p[0] = 0
	fmt.Println("05", s.items, p, s.items[:2])
	s.Push(a)
	fmt.Println("06", s.items, p)
	var sc Stack[Cell]
	sc.Push(c)
	c.v[0] = 51
	pk := sc.Peek()
	pk.v[1] = 52
	q, _ := sc.Pop()
	q.v[0] = 53
	fmt.Println("07", sc.items[:1], q, c)
	in := [][2]int{{1, 2}, {3, 4}}
	out := Map(in, func(a [2]int) [2]int { a[0] *= 10; return a })
	id := Map(in, func(a [2]int) [2]int { return a })
	id[0][0] = 77
	fmt.Println("08", in, out, id)
	pa := Ptr(a)
	pa[0] = 11
	fmt.Println("09", a, *pa)
	z := Zero[[3]int]()
	fmt.Println("10", z, len(z), Zero[Cell]())
	x, y := Pair(a)
	x[0] = 12
	fmt.Println("11", a, x, y)
	fmt.Println("12", Eq(a, y), Eq(a, x), Eq(any(a), any(y)), Eq(c, sc.items[:1][0]))
	op := Some(a)
	a[1] = 99
	w := op.Or([2]int{})
	w[0] = 98
	fmt.Println("13", op, w, a)
	oc := op
	oc.v[0] = 97
	fmt.Println("14", op, oc, op == oc)
	ch := make(chan Opt[[2]int], 2)
	ch <- op
	op.v[0] = 96
	got := <-ch
	fmt.Println("15", got, op)
	ch2 := make(chan Cell, 1)
	ch2 <- c
	c.v[0] = 0
	g1 := <-ch2
	fmt.Println("16", g1, c)
	ch2 <- c
	select {
	case g2 := <-ch2:
		g2.v[1] = 1
		fmt.Println("17", g2, c)
	}
	ch2 <- c
	close(ch2)
	for v := range ch2 {
		v.v[0]++
		fmt.Println("18", v, c)
	}
	v, ok := <-ch2
	fmt.Println("19", v, ok)
	func(cs ...[2]int) { cs[0][0] = -1; fmt.Println("20", cs) }(a, a)
	fmt.Println("21", a)
	m := map[Cell][]Cell{}
	m[c] = append(m[c], c)
	c.v[0] = 5
	m[c] = append(m[c], c, c)
	m[c][0].v[0] = 6
	fmt.Println("22", len(m), m[c], m[Cell{v: [2]int{0, 2}}])
	var i any = c
	c.v[0] = 44
	j := i
	jc := j.(Cell)
	jc.v[0] = 45
	fmt.Println("23", i, j, jc, i == j, i == any(c))
	is := []any{c, a, &c}
	c.v[1], a[1] = 33, 34
	fmt.Println("24", is[0], is[1], is[2].(*Cell).v)
	st := struct {
		a any
		c Cell
	}{c, c}
	c.v[0] = 1
	st2 := st
	st2.c.v[0] = 2
	fmt.Println("25", st, st2)
	if t, ok := i.(Cell); ok {
		t.v[0] = 3
		fmt.Println("26", t, i)
	}
	arr := [2]Cell{c, c}
	arr2 := arr
	arr2[0].v[0] = 88
	pc := &arr2[1]
	pc.v = [2]int{5, 5}
	arr = arr2
	arr2[1].v[1] = 6
	fmt.Println("27", arr, arr2, *pc, arr == arr2)
	fnr := func() [2]Cell { return arr }
	fnr2 := fnr()
	fnr2[0].v[0] = 1
	fmt.Println("28", arr[0], fnr()[0].v[0], len(fnr()))
	mc := map[string]Cell{"a": c}
	for k, v := range mc {
		v.v[0] = 999
		mc[k+"b"] = v
		v.v[0] = 998
		break
	}
	fmt.Println("29", mc)
	cv := mc["a"].v
	cv[0] = 7
	fmt.Println("30", mc["a"].v, cv)
	defer func(c Cell) { fmt.Println("32", c, c.v) }(c)
	c.v[0] = 31
	defer fmt.Println("31", c, c.v)
	c.v[0] = 32
}
