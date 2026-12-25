package main

import "fmt"

type Header struct {
	Magic [4]byte
	Len   uint32
}
type Rec struct {
	h    Header
	body [2]struct {
		k [2]byte
		v int
	}
	opts map[string][2]int
	next *Rec
}

type Visitor func(r *Rec, k [2]byte) bool

func (r *Rec) Each(f func(i int, k [2]byte) bool) {
	for i, b := range r.body {
		if !f(i, b.k) {
			return
		}
	}
}
func (r Rec) With(k [2]byte) Rec { r.body[0].k = k; r.opts["w"] = [2]int{9, 9}; return r }
func parse(b []byte) (h Header, rest []byte) {
	copy(h.Magic[:], b)
	h.Len = uint32(b[4])
	return h, b[5:]
}
func modify(a [3][2]int) (r [3][2]int) {
	r = a
	for i := range r {
		for j := range r[i] {
			r[i][j] *= 2
		}
	}
	a[0][0] = -1
	return
}

type Matrix [2][2]float64

func (m Matrix) Mul(n Matrix) (r Matrix) {
	for i := range 2 {
		for j := range 2 {
			for k := range 2 {
				r[i][j] += m[i][k] * n[k][j]
			}
		}
	}
	return
}
func (m *Matrix) MulTo(n *Matrix) { *m = m.Mul(*n) }

type Iface interface{ Get() [2]int }
type Im struct{ a [2]int }

func (i *Im) Get() [2]int { return i.a }

type Im2 [2]int

func (i Im2) Get() [2]int { return i }

type Cache struct {
	last [2]int
	hist [][2]int
	set  map[[2]int]struct{}
	cb   func([2]int)
}

func (c *Cache) Put(v [2]int) {
	c.last = v
	c.hist = append(c.hist, v)
	c.set[v] = struct{}{}
	v[0] = -100
	if c.cb != nil {
		c.cb(c.last)
	}
}

func main() {
	h, rest := parse([]byte("GIF8\x07xyz"))
	h2 := h
	h2.Magic[0] = 'g'
	fmt.Println("01", string(h.Magic[:]), string(h2.Magic[:]), h.Len, string(rest), h == h2)
	r := &Rec{h: h, opts: map[string][2]int{}}
	r.body[0].k = [2]byte{1, 2}
	w := r.With([2]byte{7, 8})
	fmt.Println("02", r.body, w.body, r.opts, w.opts)
	r.Each(func(i int, k [2]byte) bool { k[0] = 99; r.body[1].k[0]++; fmt.Println("03", i, k); return true })
	fmt.Println("04", r.body)
	a := [3][2]int{{1, 2}, {3, 4}, {5, 6}}
	b := modify(a)
	fmt.Println("05", a, b)
	m := Matrix{{1, 1}, {1, 0}}
	n := m
	n.MulTo(&m)
	n.MulTo(&n)
	fmt.Println("06", m, n)
	im := &Im{[2]int{1, 2}}
	var f Iface = im
	g := f.Get()
	g[0] = 50
	fmt.Println("07", im.a, g)
	i2 := Im2{3, 4}
	f = i2
	g = f.Get()
	g[0] = 51
	i2[1] = 52
	fmt.Println("08", i2, g, f)
	c := Cache{set: map[[2]int]struct{}{}}
	c.cb = func(v [2]int) { v[1] = -1 }
	x := [2]int{1, 1}
	c.Put(x)
	x[0] = 2
	c.Put(x)
	c.last[0] = 77
	fmt.Println("09", c.last, c.hist, c.set, x)
	c2 := c
	c2.last[1] = 78
	c2.hist[0][0] = 79
	fmt.Println("10", c.last, c2.last, c.hist)
	r2 := *r
	r2.next = r
	r2.next.h.Magic[1] = '!'
	r2.body[1].v = 5
	fmt.Println("11", string(r.h.Magic[:]), string(r2.h.Magic[:]), r.body[1].v)
	rs := []Rec{*r, r2}
	for i, q := range rs {
		q.h.Magic[0] = byte('a' + i)
		rs[1-i].h.Magic[2] = q.h.Magic[0]
	}
	fmt.Println("12", string(rs[0].h.Magic[:]), string(rs[1].h.Magic[:]))
	grid := [3][3]rune{}
	for i := range grid {
		for j := range grid[i] {
			grid[i][j] = '.'
		}
	}
	snap := [][3][3]rune{}
	for k := range 3 {
		grid[k][k] = 'x'
		snap = append(snap, grid)
	}
	for _, s := range snap {
		for _, l := range s {
			fmt.Print(string(l[:]), " ")
		}
	}
	fmt.Println("13")
	seen := map[[3][3]rune]int{}
	for i, s := range snap {
		seen[s] = i
	}
	fmt.Println("14", len(seen), seen[grid], seen[snap[0]])
	q := [][2]int{{0, 0}}
	vis := map[[2]int]bool{{0, 0}: true}
	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		for _, d := range [][2]int{{0, 1}, {1, 0}} {
			nx := cur
			nx[0] += d[0]
			nx[1] += d[1]
			if nx[0] < 3 && nx[1] < 3 && !vis[nx] {
				vis[nx] = true
				q = append(q, nx)
			}
		}
	}
	fmt.Println("15", len(vis))
	perm := [3]int{1, 2, 3}
	var all [][3]int
	var rec func(int)
	rec = func(k int) {
		if k == 3 {
			all = append(all, perm)
			return
		}
		for i := k; i < 3; i++ {
			perm[k], perm[i] = perm[i], perm[k]
			rec(k + 1)
			perm[k], perm[i] = perm[i], perm[k]
		}
	}
	rec(0)
	fmt.Println("16", all)
	st := struct{ cur, prev [2]int }{cur: [2]int{1, 2}}
	st.prev = st.cur
	st.cur[0] = 5
	st.prev, st.cur = st.cur, st.prev
	st.cur[1] = 6
	fmt.Println("17", st)
	dp := [2][4]int{{1, 1, 1, 1}}
	cur := 0
	for range 3 {
		dp[1-cur] = [4]int{}
		for j := range 4 {
			dp[1-cur][j] = dp[cur][j]
			if j > 0 {
				dp[1-cur][j] += dp[1-cur][j-1]
			}
		}
		cur = 1 - cur
	}
	fmt.Println("18", dp)
	pr, cu := [3]int{1}, [3]int{}
	for i := range 3 {
		cu[i] = pr[0] + i
		pr, cu = cu, pr
	}
	fmt.Println("19", pr, cu)
	ps, cs := &pr, &cu
	ps, cs = cs, ps
	ps[0] = 100
	fmt.Println("20", pr, cu, *cs)
}
