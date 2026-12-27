package main

import "fmt"

// A store of a type parameter's value writes into the location's own storage, as every store does in Go. Each case takes
// a slice of an array, or a pointer to one of its elements, BEFORE the call: it names the array and sees the new values.

type Box[T any] struct {
	V T
	N int
}

type Row struct {
	K [2]int
	N int
}

type Two[T any] struct{ A, B T }

type Pair [2]int

func set[T any](p *T, v T)           { *p = v }
func exchange[T any](p, q *T)        { *p, *q = *q, *p }
func swapAt[T any](s []T, i, j int)  { s[i], s[j] = s[j], s[i] }
func rotate[T any](a, b, c *T)       { *a, *b, *c = *b, *c, *a }
func setAt[T any](s []T, i int, v T) { s[i] = v }
func setTwo[T any](p, q *T, v, w T)  { *p, *q = v, w }
func call[T any](p *T, f func() T)   { *p = f() }
func whole[T any](b *Box[T], c Box[T]) {
	*b = c
}

func (b *Box[T]) Set(v T) { b.V = v }

func zero[T any](p *T) {
	var z T
	*p = z
}

func last[T any](p *T, s []T) {
	for _, *p = range s {
	}
}

func receive[T any](p *T, c chan T) bool {
	var ok bool
	*p, ok = <-c

	return ok
}

func choose[T any](p *T, c chan T) {
	select {
	case *p = <-c:
	}
}

func reverse[T any](s []T) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func sortBy[T any](s []T, less func(a, b T) bool) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && less(s[j], s[j-1]); j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// insert holds the value it moves, as an insertion sort does: the copy must not follow the stores.
func insert[T any](s []T, less func(a, b T) bool) {
	for i := 1; i < len(s); i++ {
		held := s[i]
		j := i

		for ; j > 0 && less(held, s[j-1]); j-- {
			s[j] = s[j-1]
		}

		s[j] = held
	}
}

// entry stores into maps: an entry is a value, no location, also where the map's type is a type parameter's.
func entry[M ~map[K]V, K comparable, V any](m M, n map[string]M, k K, v V, c chan V) {
	m[k] = v
	n["n"][k] = v
	n["n"][k] = n["n"][k]
	m[k], n["n"][k] = n["n"][k], m[k]

	select {
	case n["n"][k] = <-c:
	}
}

func entryOfArrays[M ~map[string][2]int](m M, v [2]int) {
	m["a"] = v
	m["a"], m["b"] = m["b"], m["a"]
	v[0] = 0
}

// old returns what p held: the value is read before the store, and stays.
func old[T any](p *T, v T) T {
	was := *p
	*p = v

	return was
}

// moved hands the old value on twice before the store.
func moved[T any](p *T, v T) (T, T) {
	x := *p
	y := x
	*p = v

	return x, y
}

// addressed stores into a local whose address went to the caller's function.
func addressed[T any](v, w T, view func(*T)) T {
	x := v
	view(&x)
	x = w

	return x
}

// kept keeps values in places of its own: a map, an interface, a local.
func kept[T any](p *T, v T) (map[int]T, any, T) {
	m := map[int]T{1: *p}
	var i any = *p
	l := *p
	*p = v

	return m, i, l
}

// The call replaces what the left side reads: Go finds the targets after it.
func afterCall[T any](x, y T) (*Two[T], *Two[T]) {
	first, second := &Two[T]{y, y}, &Two[T]{y, y}
	p := first
	f := func() (T, T) { p = second; return x, y }
	p.A, p.B = f()
	return first, second
}

func elementAfterCall[T any](s []T, x T) int {
	i := 0
	f := func() (T, int) { i++; return x, i }
	s[i], i = f()
	return i
}

func fieldAfterCall(v [2]int) (first, second Row) {
	p := &first
	f := func() ([2]int, int) { p = &second; return v, 3 }
	p.K, p.N = f()
	return
}

func main() {
	a, b, c := [2]int{1, 2}, [2]int{3, 4}, [2]int{5, 6}
	av, bv, cv, ae := a[:], b[:], c[:], &a[1]

	set(&a, [2]int{8, 9})
	fmt.Println("set:", a, av, *ae)
	exchange(&a, &b)
	fmt.Println("swap:", a, b, av, bv)
	exchange(&a, &a)
	fmt.Println("swap with itself:", a, av)
	rotate(&a, &b, &c)
	fmt.Println("rotate:", a, b, c, av, bv, cv)
	setTwo(&a, &b, b, a)
	fmt.Println("two:", a, b, av, bv)
	call(&a, func() [2]int { return c })
	c[0] = 50
	fmt.Println("call:", a, av, c)
	zero(&a)
	fmt.Println("zero:", a, av)

	av[0] = 7
	fmt.Println("through the slice:", a, *ae)

	r := [][2]int{{5, 1}, {3, 2}, {4, 3}, {1, 4}}
	r0, r3 := r[0][:], &r[3][0]
	setAt(r, 0, [2]int{6, 5})
	fmt.Println("element:", r, r0)
	swapAt(r, 0, 3)
	fmt.Println("elements:", r, r0, *r3)
	reverse(r)
	fmt.Println("reverse:", r, r0, *r3)
	less := func(x, y [2]int) bool { return x[0] < y[0] }
	sortBy(r, less)
	fmt.Println("sort:", r, r0, *r3)
	reverse(r)
	insert(r, less)
	fmt.Println("insert:", r, r0, *r3)
	last(&a, r)
	r[3][0] = 60
	fmt.Println("range:", a, av, *r3)

	x := Box[[2]int]{V: [2]int{1, 1}}
	xv, xp := x.V[:], &x
	x.Set([2]int{2, 2})
	fmt.Println("field:", x, xv)
	whole(xp, Box[[2]int]{V: [2]int{3, 3}, N: 1})
	fmt.Println("whole:", x, xv)
	set(xp, Box[[2]int]{V: [2]int{4, 4}, N: 2})
	fmt.Println("a generic struct:", x, xv)

	row := Row{K: [2]int{1, 2}}
	rowv := row.K[:]
	set(&row, Row{[2]int{5, 5}, 3})
	fmt.Println("struct:", row, rowv)

	pair := Pair{1, 2}
	pairv := pair[:]
	set(&pair, Pair{6, 6})
	fmt.Println("defined:", pair, pairv)

	n := [2][2]int{{1, 2}, {3, 4}}
	nv := n[1][:]
	set(&n, [2][2]int{{5, 6}, {7, 8}})
	fmt.Println("nested:", n, nv)

	ch := make(chan [2]int, 2)
	ch <- [2]int{10, 11}
	ch <- [2]int{12, 13}
	fmt.Println("receive:", receive(&a, ch), a, av)
	choose(&a, ch)
	fmt.Println("select:", a, av)

	was := old(&a, [2]int{14, 15})
	w1, w2 := moved(&a, [2]int{16, 17})
	w2[0] = 0
	fmt.Println("old values:", was, w1, w2, a, av)

	var lv []int
	got := addressed([2]int{1, 2}, [2]int{3, 4}, func(p *[2]int) { lv = p[:] })
	fmt.Println("a local:", got, lv)

	m, i, l := kept(&a, [2]int{18, 19})
	fmt.Println("kept:", m, i, l, a, av)

	em, en, ev := map[int][2]int{}, map[string]map[int][2]int{"n": {}}, [2]int{1, 2}
	ch <- [2]int{3, 4}
	entry(em, en, 5, ev, ch)
	ev[0] = 9
	ea := map[string][2]int{"b": {5, 6}}
	entryOfArrays(ea, ev)
	fmt.Println("entries:", em, en, ea, ev)

	words, one, two := []string{"b", "c", "a"}, 1, 2
	sortBy(words, func(x, y string) bool { return x < y })
	exchange(&one, &two)
	fmt.Println("no array:", words, one, two)

	t1, t2 := afterCall([2]int{1, 2}, [2]int{3, 4})
	rows := make([][2]int, 2)
	rowsv := rows[1][:]
	at := elementAfterCall(rows, [2]int{5, 6})
	f1, f2 := fieldAfterCall([2]int{7, 8})
	fmt.Println("after the call:", *t1, *t2, rows, rowsv, at, f1, f2)
}
