// Containers people write over arrays: a B-tree whose nodes hold their items in a fixed array and split, a skip list with
// an array of links, a priority queue over a slice, and the four largest in a fixed array.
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

const maxItems = 3

type bnode[K comparable, V any] struct {
	n     int
	items [maxItems]pair[K, V]
	kids  [maxItems + 1]*bnode[K, V]
	leaf  bool
}

type btree[K comparable, V any] struct {
	root   *bnode[K, V]
	less   func(a, b K) bool
	size   int
	splits []pair[K, V]
}

func (t *btree[K, V]) Put(k K, v V) {
	if t.root == nil {
		t.root = &bnode[K, V]{leaf: true}
	}
	if t.root.n == maxItems {
		old := t.root
		t.root = &bnode[K, V]{}
		t.root.kids[0] = old
		t.split(t.root, 0)
	}
	t.insert(t.root, k, v)
}

func (t *btree[K, V]) split(p *bnode[K, V], i int) {
	full := p.kids[i]
	mid := full.items[1]
	right := &bnode[K, V]{leaf: full.leaf, n: 1}
	right.items[0] = full.items[2]
	if !full.leaf {
		right.kids[0], right.kids[1] = full.kids[2], full.kids[3]
		full.kids[2], full.kids[3] = nil, nil
	}
	var zero pair[K, V]
	full.items[1], full.items[2] = zero, zero
	full.n = 1
	for j := p.n; j > i; j-- {
		p.items[j] = p.items[j-1]
		p.kids[j+1] = p.kids[j]
	}
	p.items[i] = mid
	p.kids[i+1] = right
	p.n++
	t.splits = append(t.splits, mid)
}

func (t *btree[K, V]) insert(n *bnode[K, V], k K, v V) {
	i := 0
	for i < n.n && t.less(n.items[i].key, k) {
		i++
	}
	if i < n.n && n.items[i].key == k {
		n.items[i].val = v
		return
	}
	if n.leaf {
		for j := n.n; j > i; j-- {
			n.items[j] = n.items[j-1]
		}
		n.items[i] = pair[K, V]{k, v}
		n.n++
		t.size++
		return
	}
	if n.kids[i].n == maxItems {
		t.split(n, i)
		if n.items[i].key == k {
			n.items[i].val = v
			return
		}
		if t.less(n.items[i].key, k) {
			i++
		}
	}
	t.insert(n.kids[i], k, v)
}

func (t *btree[K, V]) Get(k K) (v V, ok bool) {
	for n := t.root; n != nil; {
		i := 0
		for i < n.n && t.less(n.items[i].key, k) {
			i++
		}
		if i < n.n && n.items[i].key == k {
			return n.items[i].val, true
		}
		n = n.kids[i]
	}
	return
}

func (t *btree[K, V]) Walk(n *bnode[K, V], f func(pair[K, V])) {
	if n == nil {
		return
	}
	for i := 0; i < n.n; i++ {
		t.Walk(n.kids[i], f)
		f(n.items[i])
	}
	t.Walk(n.kids[n.n], f)
}

func (t *btree[K, V]) Shape(n *bnode[K, V]) string {
	if n == nil {
		return ""
	}
	out := "("
	for i := 0; i < n.n; i++ {
		out += t.Shape(n.kids[i]) + fmt.Sprint(n.items[i].key)
	}
	return out + t.Shape(n.kids[n.n]) + ")"
}

const maxLevel = 4

type snode[K comparable, V any] struct {
	key  K
	val  V
	next [maxLevel]*snode[K, V]
}

type skip[K comparable, V any] struct {
	head  snode[K, V]
	less  func(a, b K) bool
	count int
}

func (s *skip[K, V]) level() int {
	s.count++
	l := 1
	for c := s.count; c%2 == 0 && l < maxLevel; c /= 2 {
		l++
	}
	return l
}

func (s *skip[K, V]) Put(k K, v V) (old V, had bool) {
	var update [maxLevel]*snode[K, V]
	x := &s.head
	for i := maxLevel - 1; i >= 0; i-- {
		for x.next[i] != nil && s.less(x.next[i].key, k) {
			x = x.next[i]
		}
		update[i] = x
	}
	if n := x.next[0]; n != nil && n.key == k {
		old = n.val
		n.val = v
		return old, true
	}
	n := &snode[K, V]{key: k, val: v}
	for i, l := 0, s.level(); i < l; i++ {
		n.next[i] = update[i].next[i]
		update[i].next[i] = n
	}
	return
}

func (s *skip[K, V]) Del(k K) (old pair[K, V], had bool) {
	x := &s.head
	var found *snode[K, V]
	for i := maxLevel - 1; i >= 0; i-- {
		for x.next[i] != nil && s.less(x.next[i].key, k) {
			x = x.next[i]
		}
		if n := x.next[i]; n != nil && n.key == k {
			found = n
			x.next[i] = n.next[i]
		}
	}
	if found == nil {
		return
	}
	old = pair[K, V]{found.key, found.val}
	*found = snode[K, V]{}
	return old, true
}

func (s *skip[K, V]) All() (out []pair[K, V]) {
	for n := s.head.next[0]; n != nil; n = n.next[0] {
		out = append(out, pair[K, V]{n.key, n.val})
	}
	return
}

func (s *skip[K, V]) Heights() (out []int) {
	for n := s.head.next[0]; n != nil; n = n.next[0] {
		h := 0
		for h < maxLevel && n.next[h] != nil {
			h++
		}
		out = append(out, h)
	}
	return
}

type pq[T any] struct {
	items []T
	less  func(a, b T) bool
}

func (h *pq[T]) Push(v T) {
	h.items = append(h.items, v)
	for i := len(h.items) - 1; i > 0; {
		p := (i - 1) / 2
		if !h.less(h.items[i], h.items[p]) {
			break
		}
		h.items[i], h.items[p] = h.items[p], h.items[i]
		i = p
	}
}

func (h *pq[T]) Pop() T {
	top := h.items[0]
	last := len(h.items) - 1
	h.items[0] = h.items[last]
	h.items = h.items[:last]
	for i := 0; ; {
		l, r, m := 2*i+1, 2*i+2, i
		if l < last && h.less(h.items[l], h.items[m]) {
			m = l
		}
		if r < last && h.less(h.items[r], h.items[m]) {
			m = r
		}
		if m == i {
			break
		}
		tmp := h.items[i]
		h.items[i] = h.items[m]
		h.items[m] = tmp
		i = m
	}
	return top
}

// topk keeps the four largest in a fixed array, the smallest first; it is a value.
type topk[T any] struct {
	items [4]T
	n     int
}

func (t *topk[T]) Add(v T, less func(a, b T) bool) (dropped T, did bool) {
	if t.n == len(t.items) {
		if !less(t.items[0], v) {
			return v, true
		}
		dropped, did = t.items[0], true
		t.items[0] = v
	} else {
		t.items[t.n] = v
		t.n++
	}
	for i := 0; i+1 < t.n; i++ {
		for j := 0; j+1 < t.n-i; j++ {
			if less(t.items[j+1], t.items[j]) {
				t.items[j], t.items[j+1] = t.items[j+1], t.items[j]
			}
		}
	}
	return
}

func (t topk[T]) Best() T { return t.items[t.n-1] }

func btreeUnit[K comparable, V any](label string, keys []K, val func(K) V, less func(a, b K) bool, change func(V) V) {
	t := &btree[K, V]{less: less}
	for _, k := range keys[:7] {
		t.Put(k, val(k))
	}
	first, _ := t.Get(keys[0])
	first = change(first)
	snap := *t.root
	shape := t.Shape(t.root)
	kid := *t.root.kids[0]
	for _, k := range keys[7:] {
		t.Put(k, val(k))
	}
	t.Put(keys[3], change(val(keys[3])))
	var all, seen []pair[K, V]
	t.Walk(t.root, func(p pair[K, V]) {
		all = append(all, p)
		p.val = change(p.val)
		if len(seen) < 2 {
			seen = append(seen, p)
		}
	})
	again, _ := t.Get(keys[0])
	fmt.Println(label, "| first", first, again, "| shape", shape, t.Shape(t.root), "| snap", snap.n, snap.items, snap.leaf, "| kid", kid.n, kid.items, "| splits", t.splits, "| size", t.size, "| all", all, "| seen", seen)
}

func skipUnit[K comparable, V any](label string, keys []K, val func(K) V, less func(a, b K) bool, change func(V) V) {
	s := &skip[K, V]{less: less}
	for _, k := range keys {
		s.Put(k, val(k))
	}
	old, had := s.Put(keys[2], change(val(keys[2])))
	before := s.All()
	d1, ok1 := s.Del(keys[4])
	d2, ok2 := s.Del(keys[4])
	s.Put(keys[4], change(d1.val))
	head := s.head
	s.Put(keys[0], change(val(keys[0])))
	fmt.Println(label, "| old", old, had, "| before", before, "| deleted", d1, ok1, d2, ok2, "| now", s.All(), "| heights", s.Heights(), "| head", head.key, head.val, head.next[0] == s.head.next[0])
}

func pqUnit[T any](label string, vals []T, less func(a, b T) bool, change func(T) T) {
	h := &pq[T]{less: less}
	for _, v := range vals {
		h.Push(v)
	}
	var out []T
	top := h.Pop()
	keep := top
	top = change(top)
	h.Push(top)
	for len(h.items) > 0 {
		out = append(out, h.Pop())
	}
	var t topk[T]
	var dropped []T
	for _, v := range vals {
		if d, did := t.Add(v, less); did {
			dropped = append(dropped, d)
		}
	}
	saved := t
	u := t
	u.Add(change(vals[0]), less)
	t = u
	u.items[0] = change(u.items[0])
	best := saved.Best()
	fmt.Println(label, "| keep", keep, "| out", out, "| dropped", dropped, "| saved", saved.items, saved.n, "| t", t.items, "| u", u.items, "| best", best, "| still", vals)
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
	idLess := func(a, b UUID) bool { return a[0] < b[0] }
	rc := func(r rec) rec { r.sum[1] += 1000; r.id[0] = 0xee; r.name += "!"; return r }
	ac := func(a [2]int) [2]int { a[1] -= 50; return a }
	ptc := func(p pt) pt { p[0] += 100; return p }
	pc := func(p pair[pt, [2]int]) pair[pt, [2]int] {
		k, v := p.key, p.val
		k[0]++
		v[1] += 7
		return pair[pt, [2]int]{k, v}
	}
	pts := []pt{{5, 0}, {2, 1}, {8, 2}, {1, 3}, {9, 4}, {3, 5}, {7, 6}, {4, 7}, {6, 8}, {0, 9}, {5, 5}, {2, 0}}
	ars := [][2]int{{5, 0}, {2, 1}, {8, 2}, {1, 3}, {9, 4}, {3, 5}, {7, 6}, {4, 7}, {6, 8}, {0, 9}, {5, 5}, {2, 0}}
	ids := []UUID{uid(50), uid(20), uid(80), uid(10), uid(90), uid(30), uid(70), uid(40), uid(60), uid(0), uid(55), uid(25)}

	run("01 btree[pt, [2]int]", func() {
		btreeUnit("01 btree[pt, [2]int]", pts, func(k pt) [2]int { return [2]int{k[0] * 10, k[1]} }, ptLess, ac)
	})
	run("02 btree[[2]int, rec]", func() {
		btreeUnit("02 btree[[2]int, rec]", ars, func(k [2]int) rec { return mk(byte(k[0]*10 + k[1])) }, arLess, rc)
	})
	run("03 btree[UUID, pt]", func() {
		btreeUnit("03 btree[UUID, pt]", ids, func(k UUID) pt { return pt{int(k[0]), int(k[1])} }, idLess, ptc)
	})
	run("04 btree[int, pair]", func() {
		btreeUnit("04 btree[int, pair]", []int{5, 2, 8, 1, 9, 3, 7, 4, 6, 0, 11, 10}, func(k int) pair[pt, [2]int] { return pair[pt, [2]int]{pt{k, k}, [2]int{k, k * 2}} }, func(a, b int) bool { return a < b }, pc)
	})
	run("05 btree[string, string]", func() {
		btreeUnit("05 btree[string, string]", []string{"e", "b", "h", "a", "i", "c", "g", "d", "f", "0", "k", "j"}, func(k string) string { return k + k }, func(a, b string) bool { return a < b }, func(s string) string { return s + "!" })
	})

	run("06 skip[pt, [2]int]", func() {
		skipUnit("06 skip[pt, [2]int]", pts, func(k pt) [2]int { return [2]int{k[0] * 10, k[1]} }, ptLess, ac)
	})
	run("07 skip[[2]int, rec]", func() {
		skipUnit("07 skip[[2]int, rec]", ars, func(k [2]int) rec { return mk(byte(k[0]*10 + k[1])) }, arLess, rc)
	})
	run("08 skip[UUID, pair]", func() {
		skipUnit("08 skip[UUID, pair]", ids, func(k UUID) pair[pt, [2]int] { return pair[pt, [2]int]{pt{int(k[0]), 1}, [2]int{int(k[1]), 2}} }, idLess, pc)
	})

	run("09 pq[pt]", func() { pqUnit("09 pq[pt]", pts, ptLess, ptc) })
	run("10 pq[[2]int]", func() { pqUnit("10 pq[[2]int]", ars, arLess, ac) })
	run("11 pq[rec]", func() {
		pqUnit("11 pq[rec]", []rec{mk(5), mk(2), mk(8), mk(1), mk(9), mk(3)}, func(a, b rec) bool { return a.sum[0] < b.sum[0] }, rc)
	})
	run("12 pq[pair]", func() {
		pqUnit("12 pq[pair]", []pair[pt, [2]int]{{pt{5, 0}, [2]int{1, 2}}, {pt{2, 1}, [2]int{3, 4}}, {pt{8, 2}, [2]int{5, 6}}, {pt{1, 3}, [2]int{7, 8}}, {pt{9, 4}, [2]int{9, 10}}, {pt{3, 5}, [2]int{11, 12}}},
			func(a, b pair[pt, [2]int]) bool { return ptLess(a.key, b.key) }, pc)
	})
	run("13 pq[int]", func() {
		pqUnit("13 pq[int]", []int{5, 2, 8, 1, 9, 3}, func(a, b int) bool { return a < b }, func(i int) int { return i + 100 })
	})
}
