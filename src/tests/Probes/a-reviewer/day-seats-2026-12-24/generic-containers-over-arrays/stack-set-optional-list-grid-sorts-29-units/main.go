// The small generic helpers every program has, over arrays and structs with arrays: a stack, a queue, a set, an optional
// value, a linked list of values, a grid, sorting by hand, swap-remove, map and filter and reduce, memoize, undo history.
package main

import "fmt"

type UUID [16]byte
type pt [2]int
type rec struct {
	id   UUID
	sum  [2]int
	name string
}
type pair[K comparable, V any] struct {
	key K
	val V
}

func uid(b byte) (u UUID) {
	for i := range u {
		u[i] = b + byte(i)
	}
	return
}
func mk(b byte) rec { return rec{uid(b), [2]int{int(b), int(b) * 2}, fmt.Sprint("r", b)} }

type stack[T any] struct{ items []T }

func (s *stack[T]) Push(v T) { s.items = append(s.items, v) }
func (s *stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}
func (s *stack[T]) Peek() *T { return &s.items[len(s.items)-1] }
func (s stack[T]) Top() T    { return s.items[len(s.items)-1] }

type queue[T any] struct{ in, out stack[T] }

func (q *queue[T]) Put(v T) { q.in.Push(v) }
func (q *queue[T]) Take() (T, bool) {
	if len(q.out.items) == 0 {
		for {
			v, ok := q.in.Pop()
			if !ok {
				break
			}
			q.out.Push(v)
		}
	}
	return q.out.Pop()
}

type set[K comparable] map[K]struct{}

func (s set[K]) Add(k K) bool {
	if _, ok := s[k]; ok {
		return false
	}
	s[k] = struct{}{}
	return true
}
func (s set[K]) Has(k K) bool { _, ok := s[k]; return ok }

type optional[T any] struct {
	v  T
	ok bool
}

func some[T any](v T) optional[T] { return optional[T]{v, true} }
func (o optional[T]) Or(d T) T {
	if o.ok {
		return o.v
	}
	return d
}
func (o optional[T]) Map(f func(T) T) optional[T] {
	if o.ok {
		o.v = f(o.v)
	}
	return o
}
func (o *optional[T]) Take() (v T) {
	v = o.v
	*o = optional[T]{}
	return
}

type lnode[T any] struct {
	val  T
	next *lnode[T]
}

type list[T any] struct {
	head *lnode[T]
	n    int
}

func (l *list[T]) Push(v T) {
	l.head = &lnode[T]{v, l.head}
	l.n++
}
func (l *list[T]) Reverse() {
	var prev *lnode[T]
	for cur := l.head; cur != nil; {
		next := cur.next
		cur.next = prev
		prev, cur = cur, next
	}
	l.head = prev
}
func (l *list[T]) Slice() (out []T) {
	for n := l.head; n != nil; n = n.next {
		out = append(out, n.val)
	}
	return
}
func (l *list[T]) Each(f func(*T)) {
	for n := l.head; n != nil; n = n.next {
		f(&n.val)
	}
}
func (l *list[T]) SwapEnds() {
	if l.head == nil || l.head.next == nil {
		return
	}
	last := l.head
	for last.next != nil {
		last = last.next
	}
	tmp := l.head.val
	l.head.val = last.val
	last.val = tmp
}

type grid[T any] struct {
	cells [2][3]T
	note  string
}

func (g grid[T]) With(r, c int, v T) grid[T] {
	g.cells[r][c] = v
	return g
}
func (g *grid[T]) SwapRows()     { g.cells[0], g.cells[1] = g.cells[1], g.cells[0] }
func (g grid[T]) Row(r int) [3]T { return g.cells[r] }
func (g grid[T]) Flip() (out grid[T]) {
	out = g
	out.cells[0] = g.cells[1]
	out.cells[1] = g.cells[0]
	return
}

type history[T any] struct {
	cur  T
	past []T
}

func (h *history[T]) Set(v T) {
	h.past = append(h.past, h.cur)
	h.cur = v
}
func (h *history[T]) Undo() (dropped T) {
	dropped = h.cur
	h.cur = h.past[len(h.past)-1]
	h.past = h.past[:len(h.past)-1]
	return
}
func (h *history[T]) Edit(f func(*T)) {
	old := h.cur
	f(&h.cur)
	h.past = append(h.past, old)
}

func insertionSort[T any](s []T, less func(a, b T) bool) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && less(s[j], s[j-1]); j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

func selectionSort[T any](s []T, less func(a, b T) bool) {
	for i := range s {
		m := i
		for j := i + 1; j < len(s); j++ {
			if less(s[j], s[m]) {
				m = j
			}
		}
		tmp := s[i]
		s[i] = s[m]
		s[m] = tmp
	}
}

func shiftSort[T any](s []T, less func(a, b T) bool) {
	for i := 1; i < len(s); i++ {
		v := s[i]
		j := i
		for ; j > 0 && less(v, s[j-1]); j-- {
			s[j] = s[j-1]
		}
		s[j] = v
	}
}

func swapRemove[T any](s []T, i int) ([]T, T) {
	v := s[i]
	s[i] = s[len(s)-1]
	return s[:len(s)-1], v
}

func reverse[T any](s []T) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func rotateLeft[T any](s []T) {
	first := s[0]
	copy(s, s[1:])
	s[len(s)-1] = first
}

func mapOf[T, U any](s []T, f func(T) U) []U {
	out := make([]U, 0, len(s))
	for _, v := range s {
		out = append(out, f(v))
	}
	return out
}

func filterOf[T any](s []T, keep func(T) bool) (out []T) {
	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}
	return
}

func reduce[T, A any](s []T, acc A, f func(A, T) A) A {
	for _, v := range s {
		acc = f(acc, v)
	}
	return acc
}

func maxOf[T any](s []T, less func(a, b T) bool) (best T) {
	best = s[0]
	for _, v := range s[1:] {
		if less(best, v) {
			best = v
		}
	}
	return
}

func minMax[T any](s []T, less func(a, b T) bool) (lo, hi T) {
	lo, hi = s[0], s[0]
	for _, v := range s {
		if less(v, lo) {
			lo = v
		}
		if less(hi, v) {
			hi = v
		}
	}
	return
}

func memo[K comparable, V any](f func(K) V) (func(K) V, *int) {
	m := map[K]V{}
	calls := 0
	return func(k K) V {
		if v, ok := m[k]; ok {
			return v
		}
		calls++
		v := f(k)
		m[k] = v
		return v
	}, &calls
}

func groupBy[K comparable, V any](s []V, key func(V) K) (map[K][]V, []K) {
	m := map[K][]V{}
	var order []K
	for _, v := range s {
		k := key(v)
		if _, ok := m[k]; !ok {
			order = append(order, k)
		}
		m[k] = append(m[k], v)
	}
	return m, order
}

func zip[A, B any](a []A, b []B) (out []pair2[A, B]) {
	for i := range a {
		out = append(out, pair2[A, B]{a[i], b[i]})
	}
	return
}

type pair2[A, B any] struct {
	a A
	b B
}

func (p pair2[A, B]) Swap() pair2[B, A] { return pair2[B, A]{p.b, p.a} }

func stackUnit[T any](label string, vals []T, change func(T) T) {
	var s stack[T]
	for _, v := range vals {
		s.Push(v)
	}
	top := s.Top()
	p := s.Peek()
	*p = change(*p)
	top2 := s.Top()
	a, _ := s.Pop()
	a = change(a)
	s.Push(vals[0])
	b, _ := s.Pop()
	var q queue[T]
	for _, v := range vals {
		q.Put(v)
	}
	x, _ := q.Take()
	q.Put(change(x))
	y, _ := q.Take()
	var rest []T
	for {
		v, ok := q.Take()
		if !ok {
			break
		}
		rest = append(rest, v)
	}
	var e stack[T]
	_, ok := e.Pop()
	fmt.Println(label, "| top", top, top2, "| popped", a, b, "| left", s.items, "| took", x, y, "| rest", rest, ok, "| still", vals)
}

func setUnit[K comparable](label string, keys []K, change func(K) K) {
	s := set[K]{}
	var added []bool
	for _, k := range keys {
		added = append(added, s.Add(k))
	}
	k := keys[0]
	k2 := change(k)
	has := []bool{s.Has(k), s.Has(k2), s.Add(k2), s.Has(k2), s.Has(change(keys[1]))}
	m, order := groupBy(keys, func(k K) K { return k })
	f, calls := memo(func(k K) [2]K { return [2]K{k, change(k)} })
	r1 := f(keys[0])
	r1[0] = change(r1[0])
	r2 := f(keys[0])
	f(keys[1])
	fmt.Println(label, "| added", added, "| has", has, len(s), "| groups", len(m), order, len(m[keys[0]]), "| memo", r1, r2, *calls)
}

func optionalUnit[T any](label string, a, b T, change func(T) T) {
	o := some(a)
	p := o
	q := o.Map(change)
	o = optional[T]{}
	r := o.Or(b)
	t := p.Take()
	t = change(t)
	var none optional[T]
	os := []optional[T]{some(a), none, some(b)}
	os[1] = os[0]
	os[0].v = change(os[0].v)
	arr := [2]optional[T]{some(a), some(b)}
	arr2 := arr
	arr[0], arr[1] = arr[1], arr[0]
	arr2[1].v = change(arr2[1].v)
	fmt.Println(label, "| p", p, "| q", q, "| o", o, "| r", r, "| t", t, "| slice", os, "| arrays", arr, arr2)
}

func listUnit[T any](label string, vals []T, change func(T) T) {
	var l list[T]
	for _, v := range vals {
		l.Push(v)
	}
	before := l.Slice()
	l.Reverse()
	l.SwapEnds()
	mid := l.Slice()
	l.Each(func(p *T) { *p = change(*p) })
	node := *l.head
	node.val = change(node.val)
	fmt.Println(label, "| before", before, "| mid", mid, "| now", l.Slice(), "| node", node.val, "| still", vals)
}

func gridUnit[T any](label string, vals []T, change func(T) T) {
	var g grid[T]
	for i, v := range vals[:6] {
		g.cells[i/3][i%3] = v
	}
	h := g.With(0, 0, change(vals[0]))
	saved := g
	g.SwapRows()
	row := g.Row(0)
	row[0] = change(row[0])
	f := saved.Flip()
	f.cells[0][0] = change(f.cells[0][0])
	gs := []grid[T]{g, h}
	gs[0], gs[1] = gs[1], gs[0]
	gs[0].cells[1][1] = change(gs[0].cells[1][1])
	g = saved
	saved.cells[0][0] = change(saved.cells[0][0])
	var hist history[grid[T]]
	hist.Set(g)
	hist.Set(h)
	hist.Edit(func(p *grid[T]) { p.cells[0][1] = change(p.cells[0][1]) })
	d := hist.Undo()
	fmt.Println(label, "| g", g.cells, "| h", h.cells, "| saved", saved.cells, "| row", row, "| flipped", f.cells, "| gs", gs[0].cells, gs[1].cells, "| history", d.cells, hist.cur.cells, len(hist.past))
}

func sortUnit[T any](label string, vals []T, less func(a, b T) bool, change func(T) T) {
	a := append([]T(nil), vals...)
	insertionSort(a, less)
	b := append([]T(nil), vals...)
	selectionSort(b, less)
	c := append([]T(nil), vals...)
	shiftSort(c, less)
	d := append([]T(nil), vals...)
	reverse(d)
	rotateLeft(d)
	d, gone := swapRemove(d, 1)
	gone = change(gone)
	lo, hi := minMax(vals, less)
	best := maxOf(vals, less)
	best = change(best)
	ch := mapOf(vals, change)
	kept := filterOf(vals, func(v T) bool { return less(vals[0], v) })
	last := reduce(vals, vals[0], func(acc T, v T) T {
		if less(acc, v) {
			acc = v
		}
		return acc
	})
	z := zip(vals[:2], ch[:2])
	sw := z[0].Swap()
	var hist history[T]
	hist.Set(vals[0])
	hist.Set(vals[1])
	hist.Edit(func(p *T) { *p = change(*p) })
	u1 := hist.Undo()
	u2 := hist.Undo()
	fmt.Println(label, "| insertion", a, "| selection", b, "| shift", c, "| d", d, gone, "| lo hi", lo, hi, best, "| changed", ch, "| kept", kept, "| last", last, "| zip", z, sw, "| history", u1, u2, hist.cur, "| still", vals)
}

// run keeps one unit that stops from ending the others.
func run(label string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(label, "| STOPPED:", r)
		}
	}()
	f()
}

func main() {
	ptLess := func(a, b pt) bool { return a[0] < b[0] || a[0] == b[0] && a[1] < b[1] }
	arLess := func(a, b [2]int) bool { return a[0] < b[0] || a[0] == b[0] && a[1] < b[1] }
	ptc := func(p pt) pt { p[0] += 100; return p }
	ac := func(a [2]int) [2]int { a[1] -= 50; return a }
	rc := func(r rec) rec { r.sum[1] += 1000; r.id[0] = 0xee; r.name += "!"; return r }
	uc := func(u UUID) UUID { u[0] ^= 0xf0; return u }
	pc := func(p pair[pt, [2]int]) pair[pt, [2]int] {
		k, v := p.key, p.val
		k[0]++
		v[1] += 7
		return pair[pt, [2]int]{k, v}
	}
	pts := []pt{{5, 0}, {2, 1}, {8, 2}, {1, 3}, {9, 4}, {3, 5}, {2, 0}}
	ars := [][2]int{{5, 0}, {2, 1}, {8, 2}, {1, 3}, {9, 4}, {3, 5}, {2, 0}}
	recs := []rec{mk(5), mk(2), mk(8), mk(1), mk(9), mk(3), mk(4)}
	ids := []UUID{uid(50), uid(20), uid(80), uid(10), uid(90), uid(30), uid(25)}
	prs := []pair[pt, [2]int]{{pt{5, 0}, [2]int{1, 2}}, {pt{2, 1}, [2]int{3, 4}}, {pt{8, 2}, [2]int{5, 6}}, {pt{1, 3}, [2]int{7, 8}}, {pt{9, 4}, [2]int{9, 10}}, {pt{3, 5}, [2]int{11, 12}}, {pt{2, 0}, [2]int{13, 14}}}

	run("01 stack[pt]", func() { stackUnit("01 stack[pt]", pts, ptc) })
	run("02 stack[[2]int]", func() { stackUnit("02 stack[[2]int]", ars, ac) })
	run("03 stack[rec]", func() { stackUnit("03 stack[rec]", recs, rc) })
	run("04 stack[pair]", func() { stackUnit("04 stack[pair]", prs, pc) })
	run("05 stack[UUID]", func() { stackUnit("05 stack[UUID]", ids, uc) })

	run("06 set[pt]", func() { setUnit("06 set[pt]", append(pts, pts[0]), ptc) })
	run("07 set[[2]int]", func() { setUnit("07 set[[2]int]", append(ars, ars[0]), ac) })
	run("08 set[UUID]", func() { setUnit("08 set[UUID]", append(ids, ids[0]), uc) })
	run("09 set[pair]", func() { setUnit("09 set[pair]", append(prs, prs[0]), pc) })
	run("10 set[string]", func() {
		setUnit("10 set[string]", []string{"a", "b", "c", "a"}, func(s string) string { return s + "!" })
	})

	run("11 optional[pt]", func() { optionalUnit("11 optional[pt]", pts[0], pts[1], ptc) })
	run("12 optional[[2]int]", func() { optionalUnit("12 optional[[2]int]", ars[0], ars[1], ac) })
	run("13 optional[rec]", func() { optionalUnit("13 optional[rec]", recs[0], recs[1], rc) })
	run("14 optional[pair]", func() { optionalUnit("14 optional[pair]", prs[0], prs[1], pc) })

	run("15 list[pt]", func() { listUnit("15 list[pt]", pts, ptc) })
	run("16 list[[2]int]", func() { listUnit("16 list[[2]int]", ars, ac) })
	run("17 list[rec]", func() { listUnit("17 list[rec]", recs, rc) })
	run("18 list[pair]", func() { listUnit("18 list[pair]", prs, pc) })

	run("19 grid[pt]", func() { gridUnit("19 grid[pt]", pts, ptc) })
	run("20 grid[[2]int]", func() { gridUnit("20 grid[[2]int]", ars, ac) })
	run("21 grid[rec]", func() { gridUnit("21 grid[rec]", recs, rc) })
	run("22 grid[pair]", func() { gridUnit("22 grid[pair]", prs, pc) })
	run("23 grid[int]", func() { gridUnit("23 grid[int]", []int{1, 2, 3, 4, 5, 6}, func(i int) int { return i + 100 }) })

	run("24 sort[pt]", func() { sortUnit("24 sort[pt]", pts, ptLess, ptc) })
	run("25 sort[[2]int]", func() { sortUnit("25 sort[[2]int]", ars, arLess, ac) })
	run("26 sort[rec]", func() { sortUnit("26 sort[rec]", recs, func(a, b rec) bool { return a.sum[0] < b.sum[0] }, rc) })
	run("27 sort[pair]", func() {
		sortUnit("27 sort[pair]", prs, func(a, b pair[pt, [2]int]) bool { return ptLess(a.key, b.key) }, pc)
	})
	run("28 sort[UUID]", func() { sortUnit("28 sort[UUID]", ids, func(a, b UUID) bool { return a[0] < b[0] }, uc) })
	run("29 sort[int]", func() {
		sortUnit("29 sort[int]", []int{5, 2, 8, 1, 9, 3, 4}, func(a, b int) bool { return a < b }, func(i int) int { return i + 100 })
	})
}
