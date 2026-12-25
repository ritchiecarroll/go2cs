// Arrays, and structs with arrays, through iterators, package slices, sync.Pool, atomic.Pointer, atomic.Value, sync.Map
// and channels, from generic code.
package main

import (
	"cmp"
	"fmt"
	"iter"
	"slices"
	"sync"
	"sync/atomic"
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

type ring[T any] struct {
	buf     []T
	head, n int
}

func (r *ring[T]) Push(v T) {
	if r.n == len(r.buf) {
		r.buf[r.head] = v
		r.head = (r.head + 1) % len(r.buf)
		return
	}
	r.buf[(r.head+r.n)%len(r.buf)] = v
	r.n++
}

func (r *ring[T]) All() iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		for i := 0; i < r.n; i++ {
			if !yield(i, r.buf[(r.head+i)%len(r.buf)]) {
				return
			}
		}
	}
}

func (r *ring[T]) Values() iter.Seq[T] {
	return func(yield func(T) bool) {
		for i := 0; i < r.n; i++ {
			v := r.buf[(r.head+i)%len(r.buf)]
			if !yield(v) {
				return
			}
		}
	}
}

func filter[T any](seq iter.Seq[T], keep func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

func mapSeq[T, U any](seq iter.Seq[T], f func(T) U) iter.Seq[U] {
	return func(yield func(U) bool) {
		for v := range seq {
			if !yield(f(v)) {
				return
			}
		}
	}
}

func window[T any](seq iter.Seq[T]) iter.Seq2[T, T] {
	return func(yield func(T, T) bool) {
		var prev T
		first := true
		for v := range seq {
			if !first && !yield(prev, v) {
				return
			}
			prev = v
			first = false
		}
	}
}

func sortedBy[K comparable, V any](s []pair[K, V], by func(a, b K) int) []pair[K, V] {
	c := slices.Clone(s)
	slices.SortFunc(c, func(a, b pair[K, V]) int { return by(a.key, b.key) })
	return c
}

type pool[T any] struct{ p sync.Pool }

func (p *pool[T]) Get() (v T, fresh bool) {
	x := p.p.Get()
	if x == nil {
		return v, true
	}
	return x.(T), false
}
func (p *pool[T]) Put(v T) { p.p.Put(v) }

type holder[T any] struct{ p atomic.Pointer[T] }

func (h *holder[T]) Set(v T) { h.p.Store(&v) }
func (h *holder[T]) SetVar(a T) {
	var v T = a
	h.p.Store(&v)
}
func (h *holder[T]) Get() T { return *h.p.Load() }
func (h *holder[T]) Swap(v T) (old T) {
	if p := h.p.Swap(&v); p != nil {
		old = *p
	}
	return
}
func (h *holder[T]) Update(f func(T) T) {
	for {
		old := h.p.Load()
		var next T = f(*old)
		if h.p.CompareAndSwap(old, &next) {
			return
		}
	}
}

type guarded[K comparable, V any] struct {
	mu sync.RWMutex
	m  map[K]V
}

func (g *guarded[K, V]) Set(k K, v V) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.m == nil {
		g.m = map[K]V{}
	}
	g.m[k] = v
}
func (g *guarded[K, V]) Get(k K) V {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.m[k]
}

func iterUnit[T any](label string, vals []T, change func(T) T, keep func(T) bool) {
	r := &ring[T]{buf: make([]T, 4)}
	for _, v := range vals {
		r.Push(v)
	}
	var seen []T
	for i, v := range r.All() {
		v = change(v)
		seen = append(seen, v)
		if i == 1 {
			r.buf[(r.head+2)%4] = change(r.buf[(r.head+2)%4])
		}
	}
	got := slices.Collect(r.Values())
	r.Push(change(vals[0]))
	kept := slices.Collect(filter(r.Values(), keep))
	changed := slices.Collect(mapSeq(r.Values(), change))
	var firstTwo []T
	for v := range r.Values() {
		if len(firstTwo) == 2 {
			break
		}
		firstTwo = append(firstTwo, v)
	}
	var wins []pair[int, [2]T]
	n := 0
	for a, b := range window(r.Values()) {
		a = change(a)
		wins = append(wins, pair[int, [2]T]{n, [2]T{a, b}})
		n++
	}
	next, stop := iter.Pull(r.Values())
	p1, _ := next()
	r.buf[(r.head+1)%4] = change(r.buf[(r.head+1)%4])
	p2, _ := next()
	stop()
	_, more := next()
	fmt.Println(label, "| seen", seen, "| got", got, "| kept", kept, "| changed", changed, "| first two", firstTwo, "| windows", wins, "| pulled", p1, p2, more, "| ring", slices.Collect(r.Values()))
}

func slicesUnit[K comparable, V any](label string, s []pair[K, V], by func(a, b K) int, change func(V) V) {
	sorted := sortedBy(s, by)
	stable := slices.Clone(s)
	slices.SortStableFunc(stable, func(a, b pair[K, V]) int { return -by(a.key, b.key) })
	rev := slices.Clone(sorted)
	slices.Reverse(rev)
	rev[0].val = change(rev[0].val)
	i := slices.IndexFunc(sorted, func(p pair[K, V]) bool { return p.key == s[0].key })
	keys := make([]K, len(s))
	for j, p := range s {
		keys[j] = p.key
	}
	has, at := slices.Contains(keys, s[1].key), slices.Index(keys, s[2].key)
	ins := slices.Insert(slices.Clone(sorted), 1, s[0], s[0])
	ins[1].val = change(ins[1].val)
	del := slices.Delete(slices.Clone(ins), 0, 2)
	comp := slices.Compact(append(slices.Clone(keys), keys[len(keys)-1], keys[len(keys)-1]))
	pos, found := slices.BinarySearchFunc(sorted, s[1].key, func(p pair[K, V], k K) int { return by(p.key, k) })
	mx := slices.MaxFunc(s, func(a, b pair[K, V]) int { return by(a.key, b.key) })
	mn := slices.MinFunc(s, func(a, b pair[K, V]) int { return by(a.key, b.key) })
	mx.val = change(mx.val)
	fromSeq := slices.SortedFunc(slices.Values(s), func(a, b pair[K, V]) int { return by(a.key, b.key) })
	var chunks [][]K
	for c := range slices.Chunk(keys, 2) {
		chunks = append(chunks, c)
	}
	fmt.Println(label, "| sorted", sorted, "| stable", stable, "| rev", rev[0], "| index", i, has, at, "| inserted", ins[:3], "| deleted", del[0], len(del), "| compact", len(comp), "| search", pos, found,
		"| max", mx, "| min", mn, "| from seq", slices.Equal(keys, keys), len(fromSeq), fromSeq[0], "| chunks", chunks, "| still", s)
}

func poolUnit[T any](label string, a, b T, change func(T) T) {
	var p pool[T]
	_, fresh := p.Get()
	v := a
	p.Put(v)
	v = change(v)
	got, fresh2 := p.Get()
	pp := sync.Pool{New: func() any { return new(T) }}
	x := pp.Get().(*T)
	*x = b
	y := *x
	*x = change(*x)
	pp.Put(x)
	fmt.Println(label, "| fresh", fresh, fresh2, "| got", got, "| v", v, "| y", y, "| x", *x)
}

func atomicUnit[T any](label string, a, b T, change func(T) T) {
	var h holder[T]
	x := a
	h.Set(x)
	x = change(x)
	g1 := h.Get()
	h.SetVar(b)
	g2 := h.Get()
	g2 = change(g2)
	old := h.Swap(a)
	h.Update(change)
	h.Update(change)
	var av atomic.Value
	av.Store(a)
	y := a
	y = change(y)
	var ap atomic.Pointer[T]
	z := b
	ap.Store(&z)
	z = change(z)
	seen := *ap.Load()
	snap := seen
	z = change(z)
	fmt.Println(label, "| x", x, "| g1", g1, "| g2", g2, "| old", old, "| now", h.Get(), "| value", av.Load().(T), y, "| through the pointer", seen, snap, *ap.Load())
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
	ptc := func(p pt) pt { p[0] += 100; return p }
	ac := func(a [2]int) [2]int { a[1] -= 50; return a }
	rc := func(r rec) rec { r.sum[1] += 1000; r.id[0] = 0xee; r.name += "!"; return r }
	pc := func(p pair[pt, [2]int]) pair[pt, [2]int] {
		k, v := p.key, p.val
		k[0]++
		v[1] += 7
		return pair[pt, [2]int]{k, v}
	}
	uc := func(u UUID) UUID { u[0] = 0xee; return u }
	ptBy := func(a, b pt) int { return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1])) }
	arBy := func(a, b [2]int) int { return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1])) }
	idBy := func(a, b UUID) int { return cmp.Compare(a[0], b[0]) }

	run("01 iter[pt]", func() {
		iterUnit("01 iter[pt]", []pt{{1, 1}, {2, 2}, {3, 3}, {4, 4}, {5, 5}}, ptc, func(p pt) bool { return p[1]%2 == 1 })
	})
	run("02 iter[[2]int]", func() {
		iterUnit("02 iter[[2]int]", [][2]int{{1, 1}, {2, 2}, {3, 3}, {4, 4}, {5, 5}}, ac, func(a [2]int) bool { return a[0] > 2 })
	})
	run("03 iter[rec]", func() {
		iterUnit("03 iter[rec]", []rec{mk(1), mk(2), mk(3), mk(4), mk(5)}, rc, func(r rec) bool { return r.sum[0]%2 == 0 })
	})
	run("04 iter[pair]", func() {
		iterUnit("04 iter[pair]", []pair[pt, [2]int]{{pt{1, 1}, [2]int{1, 2}}, {pt{2, 2}, [2]int{3, 4}}, {pt{3, 3}, [2]int{5, 6}}, {pt{4, 4}, [2]int{7, 8}}, {pt{5, 5}, [2]int{9, 10}}}, pc, func(p pair[pt, [2]int]) bool { return p.val[0] > 3 })
	})
	run("05 iter[int]", func() {
		iterUnit("05 iter[int]", []int{1, 2, 3, 4, 5}, func(i int) int { return i + 100 }, func(i int) bool { return i%2 == 1 })
	})

	run("06 slices[pt, rec]", func() {
		slicesUnit("06 slices[pt, rec]", []pair[pt, rec]{{pt{3, 1}, mk(1)}, {pt{1, 2}, mk(2)}, {pt{2, 9}, mk(3)}, {pt{1, 1}, mk(4)}, {pt{3, 0}, mk(5)}}, ptBy, rc)
	})
	run("07 slices[[2]int, [2]int]", func() {
		slicesUnit("07 slices[[2]int, [2]int]", []pair[[2]int, [2]int]{{[2]int{3, 1}, [2]int{1, 1}}, {[2]int{1, 2}, [2]int{2, 2}}, {[2]int{2, 9}, [2]int{3, 3}}, {[2]int{1, 1}, [2]int{4, 4}}, {[2]int{3, 0}, [2]int{5, 5}}}, arBy, ac)
	})
	run("08 slices[UUID, pt]", func() {
		slicesUnit("08 slices[UUID, pt]", []pair[UUID, pt]{{uid(30), pt{1, 1}}, {uid(10), pt{2, 2}}, {uid(20), pt{3, 3}}, {uid(5), pt{4, 4}}, {uid(40), pt{5, 5}}}, idBy, ptc)
	})
	run("09 slices[string, UUID]", func() {
		slicesUnit("09 slices[string, UUID]", []pair[string, UUID]{{"c", uid(1)}, {"a", uid(2)}, {"b", uid(3)}, {"0", uid(4)}, {"d", uid(5)}}, func(a, b string) int { return cmp.Compare(a, b) }, uc)
	})

	run("10 pool[rec]", func() { poolUnit("10 pool[rec]", mk(1), mk(2), rc) })
	run("11 pool[pt]", func() { poolUnit("11 pool[pt]", pt{1, 1}, pt{2, 2}, ptc) })
	run("12 pool[[2]int]", func() { poolUnit("12 pool[[2]int]", [2]int{1, 1}, [2]int{2, 2}, ac) })
	run("13 pool[pair]", func() {
		poolUnit("13 pool[pair]", pair[pt, [2]int]{pt{1, 1}, [2]int{1, 2}}, pair[pt, [2]int]{pt{2, 2}, [2]int{3, 4}}, pc)
	})

	run("14 atomic[rec]", func() { atomicUnit("14 atomic[rec]", mk(1), mk(2), rc) })
	run("15 atomic[pt]", func() { atomicUnit("15 atomic[pt]", pt{1, 1}, pt{2, 2}, ptc) })
	run("16 atomic[[2]int]", func() { atomicUnit("16 atomic[[2]int]", [2]int{1, 1}, [2]int{2, 2}, ac) })
	run("17 atomic[UUID]", func() { atomicUnit("17 atomic[UUID]", uid(1), uid(2), uc) })
	run("18 atomic[pair]", func() {
		atomicUnit("18 atomic[pair]", pair[pt, [2]int]{pt{1, 1}, [2]int{1, 2}}, pair[pt, [2]int]{pt{2, 2}, [2]int{3, 4}}, pc)
	})
	run("19 atomic[int]", func() { atomicUnit("19 atomic[int]", 1, 2, func(i int) int { return i + 100 }) })

	var sm sync.Map
	for i := 0; i < 4; i++ {
		v := mk(byte(i))
		sm.Store(pt{i, i * 2}, v)
		v.sum[0] = -1
	}
	a1, ok1 := sm.Load(pt{2, 4})
	a2, loaded := sm.LoadOrStore(pt{9, 9}, [2]int{9, 9})
	swapped := sm.CompareAndSwap(pt{9, 9}, [2]int{9, 9}, [2]int{8, 8})
	a3, _ := sm.Load(pt{9, 9})
	var ks []pt
	sm.Range(func(k, v any) bool {
		ks = append(ks, k.(pt))
		return true
	})
	slices.SortFunc(ks, ptBy)
	fmt.Println("20 sync.Map with array keys |", a1.(rec).sum, ok1, a2, loaded, swapped, a3, ks)

	var g guarded[UUID, pair[pt, [2]int]]
	ch := make(chan pair[pt, [2]int], 8)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			p := pair[pt, [2]int]{pt{i, i}, [2]int{i * 10, i * 20}}
			g.Set(uid(byte(i)), p)
			ch <- p
			p.val[0] = -1
			ch <- p
		}(i)
	}
	wg.Wait()
	close(ch)
	var got []pair[pt, [2]int]
	for p := range ch {
		got = append(got, p)
	}
	slices.SortFunc(got, func(a, b pair[pt, [2]int]) int { return cmp.Or(ptBy(a.key, b.key), cmp.Compare(a.val[0], b.val[0])) })
	v := [2]int{1, 2}
	c2 := make(chan [2]int, 1)
	c2 <- v
	v[0] = 9
	fmt.Println("21 a guarded map and a channel |", got, g.Get(uid(2)), g.Get(uid(7)), <-c2, v)
}
