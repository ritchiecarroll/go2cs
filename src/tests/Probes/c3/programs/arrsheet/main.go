package main

import (
	"bytes"
	"container/heap"
	"container/ring"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
	"sync"
	"text/template"
	"time"
)

type A2 [2]int
type S struct {
	N int
	A [2]int
}
type Nest struct{ S S }
type Vis interface{ Visit(S) S }
type vis struct{ last S }

func (v *vis) Visit(s S) S { v.last = s; s.A[0] = -5; return s }

type PQ []S

func (p PQ) Len() int           { return len(p) }
func (p PQ) Less(i, j int) bool { return p[i].N < p[j].N }
func (p PQ) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }
func (p *PQ) Push(x any)        { *p = append(*p, x.(S)) }
func (p *PQ) Pop() any          { o := *p; x := o[len(o)-1]; *p = o[:len(o)-1]; return x }

type Cache[K comparable, V any] struct {
	mu sync.Mutex
	m  map[K]V
	l  []V
}

func (c *Cache[K, V]) Put(k K, v V) {
	if c.m == nil {
		c.m = map[K]V{}
	}
	c.m[k] = v
	c.l = append(c.l, v)
}
func (c *Cache[K, V]) Get(k K) (V, bool) { v, ok := c.m[k]; return v, ok }
func (c *Cache[K, V]) Each(f func(K, V)) {
	for k, v := range c.m {
		f(k, v)
	}
}
func (c *Cache[K, V]) Update(k K, f func(*V)) { v := c.m[k]; f(&v); c.m[k] = v }
func (c *Cache[K, V]) Last() *V               { return &c.l[len(c.l)-1] }

type Ev[T any] struct{ hs []func(T) }

func (e *Ev[T]) On(f func(T)) { e.hs = append(e.hs, f) }
func (e *Ev[T]) Fire(v T) {
	for _, h := range e.hs {
		h(v)
	}
}
func swapG[T any](a, b *T) { *a, *b = *b, *a }
func lastG[T any](s []T) T { return s[len(s)-1] }
func memo[K comparable, V any](f func(K) V) func(K) V {
	m := map[K]V{}
	return func(k K) V {
		if v, ok := m[k]; ok {
			return v
		}
		v := f(k)
		m[k] = v
		return v
	}
}
func rev[T any](s []T) []T {
	o := make([]T, len(s))
	for i, v := range s {
		o[len(s)-1-i] = v
	}
	return o
}
func grid(g [2][2]int) [2][2]int { g[0], g[1] = g[1], g[0]; return g }

var global = S{1, [2]int{1, 2}}

func getGlobal() S  { return global }
func setGlobal(s S) { global = s }
func ptrTo() *S     { return &global }

func main() {
	p := fmt.Println
	// an event to several handlers, one of which changes its copy
	var e Ev[S]
	var log []S
	e.On(func(s S) { s.A[0] = -1 })
	e.On(func(s S) { log = append(log, s); s.A[1] = -2 })
	e.On(func(s S) { log = append(log, s) })
	s := S{1, [2]int{1, 2}}
	e.Fire(s)
	s.A[0] = 100
	e.Fire(s)
	p(1, log, s)

	var c Cache[A2, S]
	k := A2{1, 2}
	c.Put(k, s)
	s.A[1], k[0] = 200, 9
	v, ok := c.Get(A2{1, 2})
	v.A[0] = -3
	w, _ := c.Get(A2{1, 2})
	p(2, v, ok, w, c.m, *c.Last())
	c.Update(A2{1, 2}, func(v *S) { v.A[0]++ })
	c.Each(func(k A2, v S) { k[0], v.A[0] = 0, 0 })
	c.Last().A[1] = 77
	p(3, c.m, c.l)

	f := memo(func(n int) [3]int { return [3]int{n, n, n} })
	x := f(1)
	x[0] = 100
	p(4, x, f(1))

	h := &PQ{}
	t := S{3, [2]int{3, 3}}
	heap.Push(h, t)
	t.N, t.A[0] = 1, 1
	heap.Push(h, t)
	t.A[0] = 50
	a := heap.Pop(h).(S)
	a.A[1] = 51
	p(5, a, *h, t)

	r := ring.New(2)
	r.Value = t
	t.A[0] = 60
	p(6, r.Value, t)

	var vi Vis = &vis{}
	u := vi.Visit(t)
	t.A[1] = 61
	p(7, u, t, vi.(*vis).last)

	g := getGlobal()
	g.A[0] = 5
	p(8, g, global)
	setGlobal(g)
	g.A[0] = 6
	q := *ptrTo()
	ptrTo().A[1] = 7
	p(9, g, global, q)

	gr := [2][2]int{{1, 2}, {3, 4}}
	gs := grid(gr)
	gr[0] = gr[1]
	gr[1][0] = 9
	p(10, gr, gs)
	row := gr[0]
	pr := &gr[0]
	row[0], pr[1] = 70, 71
	p(11, gr, row, *pr)
	gr[0], gr[1] = gr[1], gr[0]
	p(12, gr, *pr)

	m := map[string][2][2]int{"a": gr}
	n := m["a"]
	n[0][0] = 1000
	m2 := maps.Clone(m)
	m["a"] = n
	n[1][1] = 1001
	p(13, m, m2, n)

	l := [][2]int{{3, 1}, {1, 2}, {2, 3}}
	l2 := rev(l)
	l3 := slices.Clone(l)
	sort.Slice(l, func(i, j int) bool { return l[i][0] < l[j][0] })
	l[0][1] = 88
	mx := slices.MaxFunc(l, func(a, b [2]int) int { return a[0] - b[0] })
	mx[0] = 99
	p(14, l, l2, l3, mx, lastG(l))
	swapG(&l[0], &l[2])
	l[0][0]++
	p(15, l)
	l = slices.DeleteFunc(l, func(a [2]int) bool { a[0] = 0; return a[1] == 2 })
	l = append(l[:1], append([][2]int{{7, 7}}, l[1:]...)...)
	l[1][0] = 8
	p(16, l, slices.Index(l, [2]int{8, 7}), slices.Contains(l, [2]int{7, 7}))

	b, _ := json.Marshal(struct {
		A any
		B [2]int
	}{gr, row})
	var back struct {
		A [2][2]int
		B [2]int
	}
	back.B = row
	err := json.Unmarshal(b, &back)
	back.A[0][0] = -1
	p(17, string(b), err, back, gr, row)
	var buf bytes.Buffer
	in := [2]int32{1, 2}
	binary.Write(&buf, binary.LittleEndian, in)
	in[0] = 9
	var on [2]int32
	binary.Read(&buf, binary.LittleEndian, &on)
	p(18, in, on)
	var sb strings.Builder
	template.Must(template.New("t").Parse("{{range .}}{{.N}}{{index .A 0}} {{end}}")).Execute(&sb, []S{s, t})
	p(19, sb.String())

	i := 0
	var kept [][2]int
	cur := [2]int{}
loop:
	cur[i%2] += i
	kept = append(kept, cur)
	if i++; i < 4 {
		goto loop
	}
	p(20, kept)

	ch := make(chan [2]int)
	done := make(chan [][2]int)
	go func() {
		var got [][2]int
		for v := range ch {
			got = append(got, v)
			v[0] = -1
		}
		done <- got
	}()
	for j := range 3 {
		cur[0] = j
		ch <- cur
		cur[1] = 100 + j
	}
	close(ch)
	p(21, <-done)

	ns := Nest{s}
	ps := &ns.S
	cp := ns
	ps.A[0] = 1234
	arr := [3]Nest{ns, cp}
	arr[2] = arr[0]
	arr[0].S.A[0] = 4321
	p(22, ns, cp, arr)
	var ia [2]any = [2]any{ns, arr}
	ib := ia
	arr[1].S.N = 31
	ib[0] = nil
	p(23, ia, ib, ia == [2]any{ns, arr})

	err = fmt.Errorf("x: %w", ErrA{[2]int{1, 2}})
	var ea ErrA
	errors.As(err, &ea)
	ea.C[0] = 9
	p(24, err, ea, errors.Is(err, ErrA{[2]int{1, 2}}))

	var once sync.Once
	z := [2]int{1, 2}
	once.Do(func() { z2 := z; z[0] = 5; p(25, z, z2) })
	tm := time.AfterFunc(time.Hour, func() {})
	tm.Stop()
	fs := [3]func() [2]int{}
	for j := range fs {
		z[1] = j
		zz := z
		fs[j] = func() [2]int { zz[0]++; return zz }
	}
	p(26, fs[0](), fs[0](), fs[1](), fs[2](), z)
	z, y := [2]int{z[1], z[0]}, z
	p(27, z, y)
	z, y = y, z
	z[0], y = y[1], z
	p(28, z, y)
}

type ErrA struct{ C [2]int }

func (e ErrA) Error() string { return fmt.Sprint("err ", e.C) }
