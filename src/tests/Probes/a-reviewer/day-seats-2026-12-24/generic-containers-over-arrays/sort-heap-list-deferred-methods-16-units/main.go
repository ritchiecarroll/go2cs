// Package sort, container/heap and container/list over arrays from generic code, and a deferred or spawned method of a
// type parameter's own value.
package main

import (
	"container/heap"
	"container/list"
	"fmt"
	"sort"
	"sync"
)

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

func (p pt) Show(log *[]string)   { *log = append(*log, fmt.Sprint("pt", [2]int(p))) }
func (r rec) Show(log *[]string)  { *log = append(*log, fmt.Sprint("rec", r.sum, r.name)) }
func (u UUID) Show(log *[]string) { *log = append(*log, fmt.Sprint("id", u[0], u[15])) }

type shower interface{ Show(log *[]string) }

// by sorts a slice through sort.Interface, with a temporary in Swap.
type by[T any] struct {
	s    []T
	less func(a, b T) bool
}

func (b by[T]) Len() int           { return len(b.s) }
func (b by[T]) Less(i, j int) bool { return b.less(b.s[i], b.s[j]) }
func (b by[T]) Swap(i, j int) {
	tmp := b.s[i]
	b.s[i] = b.s[j]
	b.s[j] = tmp
}

// hp is a heap.Interface over a slice.
type hp[T any] struct {
	s    []T
	less func(a, b T) bool
}

func (h *hp[T]) Len() int           { return len(h.s) }
func (h *hp[T]) Less(i, j int) bool { return h.less(h.s[i], h.s[j]) }
func (h *hp[T]) Swap(i, j int)      { h.s[i], h.s[j] = h.s[j], h.s[i] }
func (h *hp[T]) Push(x any)         { h.s = append(h.s, x.(T)) }
func (h *hp[T]) Pop() any {
	old := h.s
	n := len(old)
	x := old[n-1]
	h.s = old[:n-1]
	return x
}

func sortUnit[K comparable, V any](label string, s []pair[K, V], less func(a, b K) bool, change func(V) V) {
	a := append([]pair[K, V](nil), s...)
	sort.Slice(a, func(i, j int) bool { return less(a[i].key, a[j].key) })
	b := append([]pair[K, V](nil), s...)
	sort.SliceStable(b, func(i, j int) bool { return less(b[j].key, b[i].key) })
	c := append([]pair[K, V](nil), s...)
	sort.Sort(by[pair[K, V]]{c, func(x, y pair[K, V]) bool { return less(x.key, y.key) }})
	d := append([]pair[K, V](nil), s...)
	sort.Stable(sort.Reverse(by[pair[K, V]]{d, func(x, y pair[K, V]) bool { return less(x.key, y.key) }}))
	at := sort.Search(len(a), func(i int) bool { return !less(a[i].key, s[0].key) })
	found := a[at]
	found.val = change(found.val)
	keys := make([]K, len(s))
	for i := range s {
		keys[i] = s[i].key
	}
	sort.Slice(keys, func(i, j int) bool { return less(keys[i], keys[j]) })
	fmt.Println(label, "| slice", a, "| stable", b, "| sort", c, "| reverse", d, "| search", at, found, sort.IsSorted(by[pair[K, V]]{c, func(x, y pair[K, V]) bool { return less(x.key, y.key) }}), "| keys", keys, "| still", s)
}

func heapUnit[T any](label string, vals []T, less func(a, b T) bool, change func(T) T) {
	h := &hp[T]{less: less}
	for _, v := range vals {
		heap.Push(h, v)
	}
	top := heap.Pop(h).(T)
	keep := top
	top = change(top)
	heap.Push(h, top)
	h.s[0] = change(h.s[0])
	heap.Fix(h, 0)
	gone := heap.Remove(h, 1).(T)
	var out []T
	for h.Len() > 0 {
		out = append(out, heap.Pop(h).(T))
	}
	g := &hp[T]{s: append([]T(nil), vals...), less: less}
	heap.Init(g)
	fmt.Println(label, "| keep", keep, "| gone", gone, "| out", out, "| init", g.s[0], "| still", vals)
}

func listUnit[T any](label string, vals []T, change func(T) T) {
	l := list.New()
	for _, v := range vals {
		l.PushBack(v)
	}
	f := l.Front()
	v := f.Value.(T)
	v = change(v)
	l.MoveToBack(f)
	l.InsertBefore(v, l.Front())
	gone := l.Remove(l.Back()).(T)
	var out []T
	for e := l.Front(); e != nil; e = e.Next() {
		out = append(out, e.Value.(T))
	}
	l.Front().Value = change(l.Front().Value.(T))
	fmt.Println(label, "| gone", gone, "| out", out, "| front", l.Front().Value, l.Len(), "| still", vals)
}

func deferUnit[T shower](label string, a, b T) {
	var log []string
	func() {
		v := a
		defer v.Show(&log)
		f := v.Show
		v = b
		defer v.Show(&log)
		f(&log)
		g := v.Show
		v = a
		g(&log)
	}()
	var wg sync.WaitGroup
	var spawned []string
	v := a
	wg.Add(1)
	go func(v T) {
		defer wg.Done()
		v.Show(&spawned)
	}(v)
	v = b
	wg.Wait()
	vs := []T{a, b}
	fs := make([]func(*[]string), 0, 2)
	for _, x := range vs {
		fs = append(fs, x.Show)
	}
	vs[0], vs[1] = vs[1], vs[0]
	for _, f := range fs {
		f(&log)
	}
	fmt.Println(label, "|", log, "| spawned", spawned)
}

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
	idLess := func(a, b UUID) bool { return a[0] < b[0] }
	ptc := func(p pt) pt { p[0] += 100; return p }
	ac := func(a [2]int) [2]int { a[1] -= 50; return a }
	rc := func(r rec) rec { r.sum[1] += 1000; r.id[0] = 0xee; r.name += "!"; return r }
	uc := func(u UUID) UUID { u[0] ^= 0xf0; return u }
	pts := []pt{{5, 0}, {2, 1}, {8, 2}, {1, 3}, {9, 4}, {3, 5}, {2, 0}}
	ars := [][2]int{{5, 0}, {2, 1}, {8, 2}, {1, 3}, {9, 4}, {3, 5}, {2, 0}}
	recs := []rec{mk(5), mk(2), mk(8), mk(1), mk(9), mk(3), mk(4)}
	ids := []UUID{uid(50), uid(20), uid(80), uid(10), uid(90), uid(30), uid(25)}

	run("01 sort[pt, rec]", func() {
		sortUnit("01 sort[pt, rec]", []pair[pt, rec]{{pt{3, 1}, mk(1)}, {pt{1, 2}, mk(2)}, {pt{2, 9}, mk(3)}, {pt{1, 1}, mk(4)}, {pt{3, 0}, mk(5)}}, ptLess, rc)
	})
	run("02 sort[[2]int, pt]", func() {
		sortUnit("02 sort[[2]int, pt]", []pair[[2]int, pt]{{[2]int{3, 1}, pt{1, 1}}, {[2]int{1, 2}, pt{2, 2}}, {[2]int{2, 9}, pt{3, 3}}, {[2]int{1, 1}, pt{4, 4}}, {[2]int{3, 0}, pt{5, 5}}}, arLess, ptc)
	})
	run("03 sort[UUID, [2]int]", func() {
		sortUnit("03 sort[UUID, [2]int]", []pair[UUID, [2]int]{{uid(30), [2]int{1, 1}}, {uid(10), [2]int{2, 2}}, {uid(20), [2]int{3, 3}}, {uid(5), [2]int{4, 4}}, {uid(40), [2]int{5, 5}}}, idLess, ac)
	})
	run("04 sort[string, UUID]", func() {
		sortUnit("04 sort[string, UUID]", []pair[string, UUID]{{"c", uid(1)}, {"a", uid(2)}, {"b", uid(3)}, {"0", uid(4)}, {"d", uid(5)}}, func(a, b string) bool { return a < b }, uc)
	})

	run("05 heap[pt]", func() { heapUnit("05 heap[pt]", pts, ptLess, ptc) })
	run("06 heap[[2]int]", func() { heapUnit("06 heap[[2]int]", ars, arLess, ac) })
	run("07 heap[rec]", func() { heapUnit("07 heap[rec]", recs, func(a, b rec) bool { return a.sum[0] < b.sum[0] }, rc) })
	run("08 heap[UUID]", func() { heapUnit("08 heap[UUID]", ids, idLess, uc) })
	run("09 heap[int]", func() {
		heapUnit("09 heap[int]", []int{5, 2, 8, 1, 9, 3, 4}, func(a, b int) bool { return a < b }, func(i int) int { return i + 100 })
	})

	run("10 list[pt]", func() { listUnit("10 list[pt]", pts, ptc) })
	run("11 list[[2]int]", func() { listUnit("11 list[[2]int]", ars, ac) })
	run("12 list[rec]", func() { listUnit("12 list[rec]", recs, rc) })
	run("13 list[UUID]", func() { listUnit("13 list[UUID]", ids, uc) })

	run("14 deferred and spawned[pt]", func() { deferUnit("14 deferred and spawned[pt]", pt{1, 1}, pt{2, 2}) })
	run("15 deferred and spawned[rec]", func() { deferUnit("15 deferred and spawned[rec]", mk(1), mk(2)) })
	run("16 deferred and spawned[UUID]", func() { deferUnit("16 deferred and spawned[UUID]", uid(1), uid(2)) })
}
