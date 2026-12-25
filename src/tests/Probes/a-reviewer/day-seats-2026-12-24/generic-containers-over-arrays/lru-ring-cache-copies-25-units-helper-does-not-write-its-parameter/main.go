// Containers people write over arrays: an LRU over a slice, an LRU over linked entries, a ring buffer, a ring in a fixed
// array, a cache with array keys; and the copies a generic body makes on the way.
package main

import "fmt"

type UUID [16]byte
type Hash [32]byte
type pt [2]int
type rec struct {
	id   UUID
	sum  [2]int
	name string
}
type ck struct {
	a [2]int
	s string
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
func hash(b byte) (h Hash) {
	for i := range h {
		h[i] = b ^ byte(i*7)
	}
	return
}
func mk(b byte) rec { return rec{uid(b), [2]int{int(b), int(b) * 2}, fmt.Sprint("r", b)} }

// lru keeps its entries in a slice, the newest first.
type lru[K comparable, V any] struct {
	limit int
	items []pair[K, V]
}

func (c *lru[K, V]) find(k K) int {
	for i := range c.items {
		if c.items[i].key == k {
			return i
		}
	}
	return -1
}

func (c *lru[K, V]) Get(k K) (v V, ok bool) {
	i := c.find(k)
	if i < 0 {
		return v, false
	}
	e := c.items[i]
	copy(c.items[1:i+1], c.items[:i])
	c.items[0] = e
	return e.val, true
}

func (c *lru[K, V]) Put(k K, v V) (old pair[K, V], evicted bool) {
	if i := c.find(k); i >= 0 {
		old = c.items[i]
		c.items[i].val = v
		c.Get(k)
		return old, false
	}
	if len(c.items) == c.limit {
		old = c.items[len(c.items)-1]
		evicted = true
		c.items = c.items[:len(c.items)-1]
	}
	c.items = append(c.items, pair[K, V]{})
	copy(c.items[1:], c.items)
	c.items[0] = pair[K, V]{k, v}
	return
}

func (c *lru[K, V]) Each(f func(p pair[K, V])) {
	for _, p := range c.items {
		f(p)
	}
}

func (c *lru[K, V]) Update(k K, f func(V) V) {
	if i := c.find(k); i >= 0 {
		v := c.items[i].val
		v = f(v)
		c.items[i].val = v
	}
}

func (c lru[K, V]) Snapshot() lru[K, V] {
	c.items = append([]pair[K, V](nil), c.items...)
	return c
}

// linked keeps its entries in a list and reuses the entry it evicts.
type entry[K comparable, V any] struct {
	key        K
	val        V
	prev, next *entry[K, V]
}

type linked[K comparable, V any] struct {
	limit      int
	m          map[K]*entry[K, V]
	head, tail *entry[K, V]
}

func (c *linked[K, V]) unlink(e *entry[K, V]) {
	if e.prev != nil {
		e.prev.next = e.next
	} else {
		c.head = e.next
	}
	if e.next != nil {
		e.next.prev = e.prev
	} else {
		c.tail = e.prev
	}
	e.prev, e.next = nil, nil
}

func (c *linked[K, V]) front(e *entry[K, V]) {
	e.next = c.head
	if c.head != nil {
		c.head.prev = e
	}
	c.head = e
	if c.tail == nil {
		c.tail = e
	}
}

func (c *linked[K, V]) Put(k K, v V) (old entry[K, V], evicted bool) {
	if c.m == nil {
		c.m = map[K]*entry[K, V]{}
	}
	if e, ok := c.m[k]; ok {
		old = *e
		old.prev, old.next = nil, nil
		e.val = v
		c.unlink(e)
		c.front(e)
		return old, false
	}
	var e *entry[K, V]
	if len(c.m) == c.limit {
		e = c.tail
		old = *e
		evicted = true
		c.unlink(e)
		delete(c.m, e.key)
	} else {
		e = new(entry[K, V])
	}
	e.key, e.val = k, v
	c.m[k] = e
	c.front(e)
	old.prev, old.next = nil, nil
	return
}

func (c *linked[K, V]) Get(k K) (V, bool) {
	e, ok := c.m[k]
	if !ok {
		var zero V
		return zero, false
	}
	c.unlink(e)
	c.front(e)
	return e.val, true
}

func (c *linked[K, V]) List() (out []pair[K, V]) {
	for e := c.head; e != nil; e = e.next {
		out = append(out, pair[K, V]{e.key, e.val})
	}
	return
}

// ring is a ring buffer over a slice; ring4 is one in a fixed array, a value.
type ring[T any] struct {
	buf     []T
	head, n int
}

func newRing[T any](size int) *ring[T] { return &ring[T]{buf: make([]T, size)} }

func (r *ring[T]) Push(v T) (old T, dropped bool) {
	if r.n == len(r.buf) {
		old = r.buf[r.head]
		dropped = true
		r.buf[r.head] = v
		r.head = (r.head + 1) % len(r.buf)
		return
	}
	r.buf[(r.head+r.n)%len(r.buf)] = v
	r.n++
	return
}

func (r *ring[T]) Pop() (v T, ok bool) {
	if r.n == 0 {
		return v, false
	}
	var zero T
	v = r.buf[r.head]
	r.buf[r.head] = zero
	r.head = (r.head + 1) % len(r.buf)
	r.n--
	return v, true
}

func (r *ring[T]) Slice() (out []T) {
	for i := 0; i < r.n; i++ {
		out = append(out, r.buf[(r.head+i)%len(r.buf)])
	}
	return
}

type ring4[T any] struct {
	buf     [4]T
	head, n int
}

func (r *ring4[T]) Push(v T) (old T, dropped bool) {
	if r.n == len(r.buf) {
		old = r.buf[r.head]
		dropped = true
		r.buf[r.head] = v
		r.head = (r.head + 1) % len(r.buf)
		return
	}
	r.buf[(r.head+r.n)%len(r.buf)] = v
	r.n++
	return
}

func (r ring4[T]) With(v T) ring4[T] {
	r.Push(v)
	return r
}

func (r ring4[T]) Slice() (out []T) {
	for i := 0; i < r.n; i++ {
		out = append(out, r.buf[(r.head+i)%len(r.buf)])
	}
	return
}

func (r ring4[T]) Describe() string { return fmt.Sprint(r.Slice()) }
func (r ring4[T]) Record(log *[]string) {
	*log = append(*log, fmt.Sprint(r.Slice()))
}

// cache is a generic cache; its keys are arrays.
type cache[K comparable, V any] struct {
	m     map[K]V
	order []K
	hits  int
}

func (c *cache[K, V]) Get(k K, make func(K) V) V {
	if c.m == nil {
		c.m = map[K]V{}
	}
	if v, ok := c.m[k]; ok {
		c.hits++
		return v
	}
	v := make(k)
	c.m[k] = v
	c.order = append(c.order, k)
	return v
}

func (c *cache[K, V]) Replace(k K, v V) (old V) {
	old = c.m[k]
	c.m[k] = v
	return
}

func (c *cache[K, V]) Modify(k K, f func(*V)) {
	v := c.m[k]
	f(&v)
	c.m[k] = v
}

func (c *cache[K, V]) All() (out []pair[K, V]) {
	for _, k := range c.order {
		out = append(out, pair[K, V]{k, c.m[k]})
	}
	return
}

// the copies of a generic body
func rotate[T any](x, y, z T) (T, T, T) {
	o := x
	x = y
	y = z
	z = o
	return x, y, z
}

func swapP[T any](a, b *T) {
	t := *a
	*a = *b
	*b = t
}

func keep[T any](x, y T) []T {
	o := x
	x = y
	return []T{o, x}
}

func keepPair[K comparable, V any](x, y pair[K, V]) []pair[K, V] {
	o := x
	x = y
	x.val = y.val
	return []pair[K, V]{o, x, y}
}

func walk[T any](items []T) (out []T) {
	for cur, i := items[0], 1; i < len(items); i++ {
		prev := cur
		cur = items[i]
		out = append(out, prev)
	}
	return
}

func through[T any](x, y T) (a, b T) {
	f := func(p T) T {
		q := p
		p = y
		_ = p
		return q
	}
	a = f(x)
	x = y
	b = f(x)
	return
}

func lruUnit[K comparable, V any](label string, keys []K, vals []V, change func(V) V) {
	c := &lru[K, V]{limit: 3}
	var outs []pair[K, V]
	for i := range keys {
		if old, ev := c.Put(keys[i], vals[i]); ev {
			outs = append(outs, old)
		}
	}
	old, _ := c.Put(keys[2], vals[0])
	outs = append(outs, old)
	got, _ := c.Get(keys[1])
	got = change(got)
	snap := c.Snapshot()
	for _, k := range keys {
		c.Update(k, change)
	}
	var seen []pair[K, V]
	c.Each(func(p pair[K, V]) {
		q := p
		p.val = change(p.val)
		p = outs[0]
		seen = append(seen, q, p)
	})
	fmt.Println(label, "| out", outs, "| got", got, "| now", c.items, "| snap", snap.items, "| seen", seen)
}

func linkedUnit[K comparable, V any](label string, keys []K, vals []V, change func(V) V) {
	c := &linked[K, V]{limit: 3}
	var outs []entry[K, V]
	for i := range keys {
		if old, ev := c.Put(keys[i], vals[i]); ev {
			outs = append(outs, old)
		}
	}
	old, _ := c.Put(keys[3], vals[1])
	outs = append(outs, old)
	got, _ := c.Get(keys[2])
	got = change(got)
	before := c.List()
	c.Put(keys[0], change(vals[0]))
	c.Put(keys[1], change(vals[1]))
	fmt.Println(label, "| out", outs, "| got", got, "| before", before, "| now", c.List())
}

func ringUnit[T any](label string, vals []T, change func(T) T) {
	r := newRing[T](3)
	var dropped []T
	for _, v := range vals {
		if old, d := r.Push(v); d {
			dropped = append(dropped, old)
		}
	}
	first := r.Slice()
	p, _ := r.Pop()
	q := p
	p = change(p)
	r.Push(p)
	r.Push(change(q))
	var a ring4[T]
	for _, v := range vals[:3] {
		a.Push(v)
	}
	b := a
	b.Push(vals[3])
	saved := a
	a = b
	b.buf[0] = change(b.buf[0])
	c := a.With(vals[0])
	rs := [2]ring4[T]{a, b}
	rs2 := rs
	rs2[0].Push(vals[1])
	rs[1] = rs[0]
	rs[0].buf[1] = change(rs[0].buf[1])
	x, y := saved, c
	x, y = y, x
	swapP(&x, &y)
	f := a.Describe
	var log []string
	func() {
		defer a.Record(&log)
		a = saved
		a.Push(vals[2])
	}()
	fmt.Println(label, "| dropped", dropped, "| first", first, "| now", r.Slice(), "| saved", saved.Slice(), "| a", a.Slice(), "| b", b.Slice(), "| c", c.Slice(),
		"| rs", rs[0].Slice(), rs[1].Slice(), "| rs2", rs2[0].Slice(), rs2[1].Slice(), "| x", x.Slice(), "| y", y.Slice(), "| f", f(), "| log", log)
}

func copiesUnit[T any](label string, v []T, change func(T) T) {
	a, b, c := rotate(v[0], v[1], v[2])
	x, y := v[0], v[1]
	swapP(&x, &y)
	k := keep(v[0], v[1])
	k[1] = change(k[1])
	w := walk(v)
	t1, t2 := through(v[0], v[1])
	ra, rb, rc := rotate(ring4[T]{buf: [4]T{v[0]}, n: 1}, ring4[T]{buf: [4]T{v[1]}, n: 1}, ring4[T]{buf: [4]T{v[2]}, n: 1})
	kp := keepPair(pair[int, T]{1, v[0]}, pair[int, T]{2, v[1]})
	kp[2].val = change(kp[2].val)
	kr := keep(ring4[T]{buf: [4]T{v[0]}, n: 1}, ring4[T]{buf: [4]T{v[1]}, n: 1})
	kr[1].buf[0] = change(kr[1].buf[0])
	wr := walk([]pair[int, T]{{1, v[0]}, {2, v[1]}, {3, v[2]}})
	tp1, tp2 := through(pair[int, T]{1, v[0]}, pair[int, T]{2, v[1]})
	fmt.Println(label, "| rotate", a, b, c, "| swap", x, y, "| keep", k, "| walk", w, "| through", t1, t2, "| rings", ra.Slice(), rb.Slice(), rc.Slice(),
		"| pairs", kp, "| kept rings", kr[0].Slice(), kr[1].Slice(), "| walked pairs", wr, "| through pairs", tp1, tp2, "| still", v)
}

func cacheUnit[K comparable, V any](label string, keys []K, made func(K) V, change func(V) V) {
	var c cache[K, V]
	for _, k := range keys {
		c.Get(k, made)
	}
	v := c.Get(keys[0], made)
	v = change(v)
	old := c.Replace(keys[1], v)
	c.Modify(keys[2], func(p *V) { *p = change(*p) })
	all := c.All()
	c.Modify(keys[0], func(p *V) { *p = change(change(*p)) })
	k0 := keys[0]
	keys[0] = keys[1]
	_, has := c.m[k0]
	fmt.Println(label, "| old", old, "| all", all, "| now", c.All(), "| hits", c.hits, len(c.m), has)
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
	hc := func(h Hash) Hash { h[0] ^= 0xff; return h }
	rc := func(r rec) rec { r.sum[1] += 1000; r.id[0] = 0xee; r.name += "!"; return r }
	ac := func(a [2]int) [2]int { a[1] -= 50; return a }
	pc := func(p pair[pt, [2]int]) pair[pt, [2]int] {
		k, v := p.key, p.val
		k[0]++
		v[1] += 7
		return pair[pt, [2]int]{k, v}
	}
	sh := func(h Hash) [2]byte { return [2]byte{h[0], h[1]} }
	_ = sh

	run("01 lru[pt, [2]int]", func() {
		lruUnit("01 lru[pt, [2]int]", []pt{{1, 1}, {2, 2}, {3, 3}, {4, 4}, {5, 5}}, [][2]int{{10, 11}, {20, 21}, {30, 31}, {40, 41}, {50, 51}}, ac)
	})
	run("02 lru[UUID, rec]", func() {
		lruUnit("02 lru[UUID, rec]", []UUID{uid(1), uid(2), uid(3), uid(4), uid(5)}, []rec{mk(1), mk(2), mk(3), mk(4), mk(5)}, rc)
	})
	run("03 lru[[2]int, pt]", func() {
		lruUnit("03 lru[[2]int, pt]", [][2]int{{1, 1}, {2, 2}, {3, 3}, {4, 4}, {5, 5}}, []pt{{10, 11}, {20, 21}, {30, 31}, {40, 41}, {50, 51}}, ptc)
	})
	run("04 lru[string, pair]", func() {
		lruUnit("04 lru[string, pair]", []string{"a", "b", "c", "d", "e"}, []pair[pt, [2]int]{{pt{1, 1}, [2]int{1, 2}}, {pt{2, 2}, [2]int{3, 4}}, {pt{3, 3}, [2]int{5, 6}}, {pt{4, 4}, [2]int{7, 8}}, {pt{5, 5}, [2]int{9, 10}}}, pc)
	})
	run("05 lru[ck, [4]byte]", func() {
		lruUnit("05 lru[ck, [4]byte]", []ck{{[2]int{1, 1}, "a"}, {[2]int{2, 2}, "b"}, {[2]int{3, 3}, "c"}, {[2]int{4, 4}, "d"}, {[2]int{5, 5}, "e"}}, [][4]byte{{1}, {2}, {3}, {4}, {5}}, func(b [4]byte) [4]byte { b[3] = 9; return b })
	})

	run("06 linked[pt, [2]int]", func() {
		linkedUnit("06 linked[pt, [2]int]", []pt{{1, 1}, {2, 2}, {3, 3}, {4, 4}, {5, 5}}, [][2]int{{10, 11}, {20, 21}, {30, 31}, {40, 41}, {50, 51}}, ac)
	})
	run("07 linked[UUID, rec]", func() {
		linkedUnit("07 linked[UUID, rec]", []UUID{uid(1), uid(2), uid(3), uid(4), uid(5)}, []rec{mk(1), mk(2), mk(3), mk(4), mk(5)}, rc)
	})
	run("08 linked[[2]int, pair]", func() {
		linkedUnit("08 linked[[2]int, pair]", [][2]int{{1, 1}, {2, 2}, {3, 3}, {4, 4}, {5, 5}}, []pair[pt, [2]int]{{pt{1, 1}, [2]int{1, 2}}, {pt{2, 2}, [2]int{3, 4}}, {pt{3, 3}, [2]int{5, 6}}, {pt{4, 4}, [2]int{7, 8}}, {pt{5, 5}, [2]int{9, 10}}}, pc)
	})

	run("09 ring[pt]", func() { ringUnit("09 ring[pt]", []pt{{1, 1}, {2, 2}, {3, 3}, {4, 4}, {5, 5}}, ptc) })
	run("10 ring[[2]int]", func() { ringUnit("10 ring[[2]int]", [][2]int{{1, 1}, {2, 2}, {3, 3}, {4, 4}, {5, 5}}, ac) })
	run("11 ring[rec]", func() { ringUnit("11 ring[rec]", []rec{mk(1), mk(2), mk(3), mk(4), mk(5)}, rc) })
	run("12 ring[pair]", func() {
		ringUnit("12 ring[pair]", []pair[pt, [2]int]{{pt{1, 1}, [2]int{1, 2}}, {pt{2, 2}, [2]int{3, 4}}, {pt{3, 3}, [2]int{5, 6}}, {pt{4, 4}, [2]int{7, 8}}, {pt{5, 5}, [2]int{9, 10}}}, pc)
	})
	run("13 ring[int]", func() { ringUnit("13 ring[int]", []int{1, 2, 3, 4, 5}, func(i int) int { return i + 100 }) })
	run("14 ring[string]", func() {
		ringUnit("14 ring[string]", []string{"a", "b", "c", "d", "e"}, func(s string) string { return s + "!" })
	})

	run("15 copies[pt]", func() { copiesUnit("15 copies[pt]", []pt{{1, 1}, {2, 2}, {3, 3}}, ptc) })
	run("16 copies[[2]int]", func() { copiesUnit("16 copies[[2]int]", [][2]int{{1, 1}, {2, 2}, {3, 3}}, ac) })
	run("17 copies[rec]", func() { copiesUnit("17 copies[rec]", []rec{mk(1), mk(2), mk(3)}, rc) })
	run("18 copies[pair]", func() {
		copiesUnit("18 copies[pair]", []pair[pt, [2]int]{{pt{1, 1}, [2]int{1, 2}}, {pt{2, 2}, [2]int{3, 4}}, {pt{3, 3}, [2]int{5, 6}}}, pc)
	})
	run("19 copies[int]", func() { copiesUnit("19 copies[int]", []int{1, 2, 3}, func(i int) int { return i + 100 }) })
	run("20 copies[UUID]", func() {
		copiesUnit("20 copies[UUID]", []UUID{uid(1), uid(2), uid(3)}, func(u UUID) UUID { u[0] = 0xee; return u })
	})

	run("21 cache[[2]int, rec]", func() {
		cacheUnit("21 cache[[2]int, rec]", [][2]int{{1, 1}, {2, 2}, {3, 3}}, func(k [2]int) rec { return mk(byte(k[0])) }, rc)
	})
	run("22 cache[pt, [2]int]", func() {
		cacheUnit("22 cache[pt, [2]int]", []pt{{1, 1}, {2, 2}, {3, 3}}, func(k pt) [2]int { return [2]int{k[0] * 10, k[1] * 20} }, ac)
	})
	run("23 cache[UUID, Hash]", func() {
		cacheUnit("23 cache[UUID, Hash]", []UUID{uid(1), uid(2), uid(3)}, func(k UUID) Hash { return hash(k[0]) }, hc)
	})
	run("24 cache[ck, pair]", func() {
		cacheUnit("24 cache[ck, pair]", []ck{{[2]int{1, 1}, "a"}, {[2]int{2, 2}, "b"}, {[2]int{3, 3}, "c"}}, func(k ck) pair[pt, [2]int] { return pair[pt, [2]int]{pt(k.a), k.a} }, pc)
	})
	run("25 cache[[2]pt, []int]", func() {
		cacheUnit("25 cache[[2]pt, []int]", [][2]pt{{{1, 1}, {1, 2}}, {{2, 1}, {2, 2}}, {{3, 1}, {3, 2}}}, func(k [2]pt) []int { return []int{k[0][0], k[1][1]} }, func(s []int) []int { return append(s, len(s)) })
	})
}
