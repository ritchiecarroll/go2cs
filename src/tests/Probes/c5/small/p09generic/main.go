package main

import (
	"cmp"
	"errors"
	"fmt"
	"iter"
	"slices"
	"sort"
	"strings"
	"sync"
)

type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~float32 | ~float64
}
type Option[T any] struct {
	v  T
	ok bool
}

func Some[T any](v T) Option[T] { return Option[T]{v, true} }
func None[T any]() Option[T]    { return Option[T]{} }
func (o Option[T]) OrElse(d T) T {
	if o.ok {
		return o.v
	}
	return d
}
func (o Option[T]) String() string {
	if !o.ok {
		return "None"
	}
	return fmt.Sprintf("Some(%v)", o.v)
}

type Result[T any] struct {
	Val T
	Err error
}

func Try[T any](f func() (T, error)) (r Result[T]) {
	defer func() {
		if e := recover(); e != nil {
			r.Err = fmt.Errorf("panic: %v", e)
		}
	}()
	r.Val, r.Err = f()
	return
}

type LRU[K comparable, V any] struct {
	cap   int
	order []K
	data  map[K]V
	onEv  func(K, V)
}

func NewLRU[K comparable, V any](n int, ev func(K, V)) *LRU[K, V] {
	return &LRU[K, V]{cap: n, data: make(map[K]V), onEv: ev}
}
func (l *LRU[K, V]) touch(k K) {
	if i := slices.Index(l.order, k); i >= 0 {
		l.order = append(l.order[:i], l.order[i+1:]...)
	}
	l.order = append(l.order, k)
}
func (l *LRU[K, V]) Get(k K) (v V, ok bool) {
	if v, ok = l.data[k]; ok {
		l.touch(k)
	}
	return
}
func (l *LRU[K, V]) Put(k K, v V) {
	l.data[k] = v
	l.touch(k)
	if len(l.order) > l.cap {
		old := l.order[0]
		l.order = l.order[1:]
		if l.onEv != nil {
			l.onEv(old, l.data[old])
		}
		delete(l.data, old)
	}
}

type Heap[T any] struct {
	xs   []T
	less func(a, b T) bool
}

func (h *Heap[T]) Push(x T) {
	h.xs = append(h.xs, x)
	for i := len(h.xs) - 1; i > 0; {
		p := (i - 1) / 2
		if !h.less(h.xs[i], h.xs[p]) {
			break
		}
		h.xs[i], h.xs[p] = h.xs[p], h.xs[i]
		i = p
	}
}
func (h *Heap[T]) Pop() (top T, ok bool) {
	if len(h.xs) == 0 {
		return
	}
	top = h.xs[0]
	n := len(h.xs) - 1
	h.xs[0] = h.xs[n]
	h.xs = h.xs[:n]
	for i := 0; ; {
		c := 2*i + 1
		if c >= n {
			break
		}
		if c+1 < n && h.less(h.xs[c+1], h.xs[c]) {
			c++
		}
		if !h.less(h.xs[c], h.xs[i]) {
			break
		}
		h.xs[i], h.xs[c] = h.xs[c], h.xs[i]
		i = c
	}
	return top, true
}

type Graph[K cmp.Ordered] map[K]map[K]int

func (g Graph[K]) Edge(a, b K, w int) {
	for _, e := range [][2]K{{a, b}, {b, a}} {
		if g[e[0]] == nil {
			g[e[0]] = map[K]int{}
		}
		g[e[0]][e[1]] = w
	}
}
func (g Graph[K]) Dijkstra(src K) map[K]int {
	type item struct {
		k K
		d int
	}
	dist := map[K]int{src: 0}
	h := Heap[item]{less: func(a, b item) bool { return a.d < b.d }}
	h.Push(item{src, 0})
	for {
		it, ok := h.Pop()
		if !ok {
			return dist
		}
		if it.d > dist[it.k] {
			continue
		}
		for n, w := range g[it.k] {
			if d, seen := dist[n]; !seen || it.d+w < d {
				dist[n] = it.d + w
				h.Push(item{n, it.d + w})
			}
		}
	}
}
func SumBy[T any, N Number](xs []T, f func(T) N) (s N) {
	for _, x := range xs {
		s += f(x)
	}
	return s
}
func MaxOf[T cmp.Ordered](x T, rest ...T) T {
	for _, r := range rest {
		if r > x {
			x = r
		}
	}
	return x
}
func Keys[M ~map[K]V, K cmp.Ordered, V any](m M) []K {
	r := make([]K, 0, len(m))
	for k := range m {
		r = append(r, k)
	}
	sort.Slice(r, func(i, j int) bool { return r[i] < r[j] })
	return r
}
func Chunk[T any](xs []T, n int) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		for i := 0; i < len(xs); i += n {
			if !yield(xs[i:min(i+n, len(xs))]) {
				return
			}
		}
	}
}
func Zip[A, B any](as []A, bs []B) iter.Seq2[A, B] {
	return func(yield func(A, B) bool) {
		for i := range min(len(as), len(bs)) {
			if !yield(as[i], bs[i]) {
				return
			}
		}
	}
}

type Celsius float32
type SafeMap[K comparable, V any] struct {
	m sync.Map
}

func (s *SafeMap[K, V]) Store(k K, v V) { s.m.Store(k, v) }
func (s *SafeMap[K, V]) Load(k K) (V, bool) {
	v, ok := s.m.Load(k)
	if !ok {
		var z V
		return z, false
	}
	return v.(V), true
}

type Numeric[T Number] struct{ vals []T }

func (n Numeric[T]) Mean() float64 {
	var t T
	for _, v := range n.vals {
		t += v
	}
	return float64(t) / float64(len(n.vals))
}

type Stringish interface{ ~string }

func Join[S Stringish](xs []S, sep S) S {
	var sb strings.Builder
	for i, x := range xs {
		if i > 0 {
			sb.WriteString(string(sep))
		}
		sb.WriteString(string(x))
	}
	return S(sb.String())
}

type Path string

func main() {
	fmt.Println(Some(3), None[string](), Some("x").OrElse("y"), None[float64]().OrElse(2.5))
	fmt.Printf("%v %+v %T\n", Option[int]{}, struct{ O Option[bool] }{Some(true)}, Some([]int{1}))
	fmt.Println(Try(func() (int, error) { return 1, nil }), Try(func() (string, error) { return "", errors.New("e") }), Try(func() (int, error) { var a []int; return a[1], nil }).Err)
	l := NewLRU(2, func(k string, v int) { fmt.Print("evict ", k, v, "; ") })
	l.Put("a", 1)
	l.Put("b", 2)
	l.Get("a")
	l.Put("c", 3)
	_, ok := l.Get("b")
	l.data["a"] += 10
	fmt.Println(ok, l.order, l.data)
	g := Graph[string]{}
	g.Edge("a", "b", 4)
	g.Edge("a", "c", 1)
	g.Edge("c", "b", 2)
	g.Edge("b", "d", 5)
	fmt.Println(g.Dijkstra("a"), Keys(g), Keys(map[int]bool{3: true, 1: false}))
	type emp struct {
		name string
		pay  float64
		age  int8
	}
	es := []emp{{"a", 10.5, 30}, {"b", 20, 40}}
	fmt.Println(SumBy(es, func(e emp) float64 { return e.pay }), SumBy(es, func(e emp) int8 { return e.age * 2 }), MaxOf(1, 5, 3), MaxOf("a", "c", "b"), MaxOf(Celsius(1.5)))
	for c := range Chunk([]int{1, 2, 3, 4, 5}, 2) {
		fmt.Print(c, len(c), " ")
	}
	for a, b := range Zip([]string{"x", "y", "z"}, []rune("αβ")) {
		fmt.Print(a, string(b), " ")
	}
	fmt.Println()
	var sm SafeMap[string, []int]
	sm.Store("k", []int{1})
	v, ok := sm.Load("k")
	v2, ok2 := sm.Load("q")
	fmt.Println(v, ok, v2 == nil, ok2)
	fmt.Println(Numeric[Celsius]{[]Celsius{1, 2, 4}}.Mean(), Numeric[int]{[]int{1, 2}}.Mean(), Join([]Path{"a", "b"}, "/"))
	slices.SortFunc(es, func(a, b emp) int {
		return cmp.Or(-cmp.Compare(a.pay, b.pay), strings.Compare(a.name, b.name))
	})
	fmt.Println(es)
	next, stop := iter.Pull(Chunk([]string{"p", "q", "r"}, 2))
	x1, k1 := next()
	x2, k2 := next()
	_, k3 := next()
	stop()
	fmt.Println(x1, k1, x2, k2, k3)
}
