// Generic containers a newcomer writes: a tree, a set, a heap, an option, a result, a linked list, a graph, an event map.
package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"maps"
	"slices"
	"strconv"
	"strings"
)

type Tree[K cmp.Ordered, V any] struct {
	root *node[K, V]
	size int
}
type node[K cmp.Ordered, V any] struct {
	key         K
	val         V
	left, right *node[K, V]
}

func (t *Tree[K, V]) Set(k K, v V) (old V, replaced bool) {
	p := &t.root
	for *p != nil {
		switch c := cmp.Compare(k, (*p).key); {
		case c < 0:
			p = &(*p).left
		case c > 0:
			p = &(*p).right
		default:
			old, (*p).val = (*p).val, v
			return old, true
		}
	}
	*p = &node[K, V]{key: k, val: v}
	t.size++
	return
}
func (t *Tree[K, V]) Ref(k K) *V {
	for n := t.root; n != nil; {
		if k == n.key {
			return &n.val
		} else if k < n.key {
			n = n.left
		} else {
			n = n.right
		}
	}
	return nil
}
func (n *node[K, V]) walk(yield func(K, V) bool) bool {
	return n == nil || n.left.walk(yield) && yield(n.key, n.val) && n.right.walk(yield)
}
func (t *Tree[K, V]) All() iter.Seq2[K, V] { return func(y func(K, V) bool) { t.root.walk(y) } }
func (n *node[K, V]) height() int {
	if n == nil {
		return 0
	}
	return 1 + max(n.left.height(), n.right.height())
}

type Set[T comparable] map[T]struct{}

func SetOf[T comparable](xs ...T) Set[T] {
	s := make(Set[T], len(xs))
	for _, x := range xs {
		s[x] = struct{}{}
	}
	return s
}
func (s Set[T]) Has(x T) bool { _, ok := s[x]; return ok }
func (s Set[T]) Union(o Set[T]) Set[T] {
	r := maps.Clone(s)
	for x := range o {
		r[x] = struct{}{}
	}
	return r
}
func (s Set[T]) Minus(o Set[T]) Set[T] {
	r := Set[T]{}
	for x := range s {
		if !o.Has(x) {
			r[x] = struct{}{}
		}
	}
	return r
}
func Sorted[T cmp.Ordered](s Set[T]) []T { return slices.Sorted(maps.Keys(s)) }

type Heap[T any] struct {
	data []T
	less func(a, b T) bool
}

func (h *Heap[T]) Push(xs ...T) {
	for _, x := range xs {
		h.data = append(h.data, x)
		for i := len(h.data) - 1; i > 0; {
			p := (i - 1) / 2
			if !h.less(h.data[i], h.data[p]) {
				break
			}
			h.data[i], h.data[p] = h.data[p], h.data[i]
			i = p
		}
	}
}
func (h *Heap[T]) Pop() (top T, ok bool) {
	if len(h.data) == 0 {
		return
	}
	top, ok = h.data[0], true
	last := len(h.data) - 1
	h.data[0] = h.data[last]
	h.data = h.data[:last]
	for i := 0; ; {
		m := i
		for _, c := range [2]int{2*i + 1, 2*i + 2} {
			if c < last && h.less(h.data[c], h.data[m]) {
				m = c
			}
		}
		if m == i {
			return
		}
		h.data[i], h.data[m] = h.data[m], h.data[i]
		i = m
	}
}

type Option[T any] struct {
	v  T
	ok bool
}

func Some[T any](v T) Option[T]  { return Option[T]{v, true} }
func None[T any]() (o Option[T]) { return }
func (o Option[T]) Or(d T) T {
	if o.ok {
		return o.v
	}
	return d
}
func (o Option[T]) MarshalJSON() ([]byte, error) {
	if !o.ok {
		return []byte("null"), nil
	}
	return json.Marshal(o.v)
}
func (o *Option[T]) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*o = Option[T]{}
		return nil
	}
	o.ok = true
	return json.Unmarshal(b, &o.v)
}
func Then[T, U any](o Option[T], f func(T) (U, error)) Option[U] {
	if o.ok {
		if u, err := f(o.v); err == nil {
			return Some(u)
		}
	}
	return None[U]()
}

type Number interface {
	~int | ~int64 | ~float64
}
type Pair[A, B any] struct {
	First  A
	Second B
}
type List[T any] struct {
	head, tail *elem[T]
	n          int
}
type elem[T any] struct {
	T    T
	next *elem[T]
}

func (l *List[T]) Push(v T) *List[T] {
	e := &elem[T]{T: v}
	if l.tail == nil {
		l.head = e
	} else {
		l.tail.next = e
	}
	l.tail = e
	l.n++
	return l
}
func (l *List[T]) Reverse() {
	var prev *elem[T]
	l.tail = l.head
	for e := l.head; e != nil; {
		e.next, prev, e = prev, e, e.next
	}
	l.head = prev
}
func (l List[T]) Values() (out []T) {
	for e := l.head; e != nil; e = e.next {
		out = append(out, e.T)
	}
	return
}
func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}
func Filter[S ~[]E, E any](s S, keep func(E) bool) S {
	out := s[:0:0]
	for _, e := range s {
		if keep(e) {
			out = append(out, e)
		}
	}
	return out
}
func Reduce[T, A any](xs []T, a A, f func(A, T) A) A {
	for _, x := range xs {
		a = f(a, x)
	}
	return a
}
func Sum[T Number](xs ...T) (s T) {
	for _, x := range xs {
		s += x
	}
	return
}
func GroupBy[K comparable, V any](xs []V, key func(V) K) map[K][]V {
	m := map[K][]V{}
	for _, x := range xs {
		m[key(x)] = append(m[key(x)], x)
	}
	return m
}
func CountBy[K comparable, V any](xs []V, key func(V) K) map[K]int {
	m := make(map[K]int)
	for _, x := range xs {
		m[key(x)]++
	}
	return m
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
func Collect[A, B any](s iter.Seq2[A, B]) (ps []Pair[A, B]) {
	for a, b := range s {
		ps = append(ps, Pair[A, B]{a, b})
	}
	return
}
func Memo[K comparable, V any](f func(K) V) func(K) V {
	seen := map[K]V{}
	return func(k K) V {
		if v, ok := seen[k]; ok {
			return v
		}
		v := f(k)
		seen[k] = v
		return v
	}
}
func Ptr[T any](v T) *T { return &v }
func Keys[M ~map[K]V, K cmp.Ordered, V any](m M) []K {
	ks := make([]K, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	slices.Sort(ks)
	return ks
}

type Graph[N cmp.Ordered] struct{ edges map[N]map[N]int }

func (g *Graph[N]) Link(a, b N, w int) *Graph[N] {
	if g.edges == nil {
		g.edges = make(map[N]map[N]int)
	}
	for _, p := range [][2]N{{a, b}, {b, a}} {
		if g.edges[p[0]] == nil {
			g.edges[p[0]] = map[N]int{}
		}
		g.edges[p[0]][p[1]] += w
	}
	return g
}
func (g Graph[N]) Dijkstra(src N) map[N]int {
	dist := map[N]int{}
	h := Heap[Pair[N, int]]{less: func(a, b Pair[N, int]) bool { return a.Second < b.Second }}
	h.Push(Pair[N, int]{src, 0})
	for p, ok := h.Pop(); ok; p, ok = h.Pop() {
		if _, done := dist[p.First]; done {
			continue
		}
		dist[p.First] = p.Second
		for n, w := range g.edges[p.First] {
			h.Push(Pair[N, int]{n, p.Second + w})
		}
	}
	return dist
}

type Emitter[E any] struct{ subs map[string][]func(E) error }

func (m *Emitter[E]) On(n string, f func(E) error) func() {
	if m.subs == nil {
		m.subs = map[string][]func(E) error{}
	}
	m.subs[n] = append(m.subs[n], f)
	i := len(m.subs[n]) - 1
	return func() { m.subs[n][i] = nil }
}
func (m *Emitter[E]) Emit(n string, e E) (err error) {
	for _, f := range m.subs[n] {
		if f != nil {
			err = errors.Join(err, f(e))
		}
	}
	return
}

type Celsius float64
type IDs []int
type config struct {
	Name  string       `json:"name"`
	Port  Option[int]  `json:"port"`
	Debug Option[bool] `json:"debug"`
	Tags  *[]string    `json:"tags,omitempty"`
	Extra Pair[int, *string]
}

func main() {
	var t Tree[string, []int]
	for i, w := range strings.Fields("the quick brown fox jumps over the lazy dog the end") {
		if r := t.Ref(w); r != nil {
			*r = append(*r, i)
			continue
		}
		t.Set(w, []int{i})
	}
	for k, v := range t.All() {
		if k > "q" {
			break
		}
		fmt.Print(k, v, " ")
	}
	old, ok := t.Set("the", nil)
	fmt.Println(t.size, t.root.height(), old, ok, t.Ref("zzz") == nil)
	a, b := SetOf(1, 2, 3), SetOf(3, 4)
	fmt.Println(Sorted(a.Union(b)), Sorted(a.Minus(b)), a.Has(9), len(a), SetOf("x"))
	h := Heap[string]{less: func(a, b string) bool { return len(a) < len(b) || len(a) == len(b) && a < b }}
	h.Push("ccc", "a", "bb", "dddd", "b")
	for s, ok := h.Pop(); ok; s, ok = h.Pop() {
		fmt.Print(s, " ")
	}
	fmt.Println(h.data, cap(h.data) > 0)
	o := Then(Some("42"), strconv.Atoi)
	fmt.Println(o, o.Or(1), Then(Some("x"), strconv.Atoi).Or(-1), None[error]().Or(errors.New("dflt")), Some(Some(1)).v.v)
	l := (&List[rune]{}).Push('a').Push('b').Push('c')
	l.Reverse()
	l.Push('!')
	fmt.Println(string(l.Values()), l.n, l.head.T, *l.tail)
	ids := IDs{1, 2, 3, 4, 5, 6}
	ev := Filter(ids, func(i int) bool { return i%2 == 0 })
	fmt.Printf("%T %v %v\n", ev, ev, Map(ev, func(i int) string { return strings.Repeat("#", i) }))
	fmt.Println(Reduce(ids, "", func(a string, i int) string { return a + strconv.Itoa(i) }), Sum(1.5, 2), Sum[Celsius](1, 2.5), Sum[int]())
	words := []string{"apple", "avocado", "bean", "cherry", "blueberry"}
	g := GroupBy(words, func(s string) byte { return s[0] })
	fmt.Println(g['b'], len(g), Keys(g), CountBy(words, func(s string) bool { return len(s) > 5 }))
	fmt.Println(Collect(Zip(words, ids)), Collect(maps.All(map[string]int{"k": 1})))
	calls := 0
	var fib func(int) int
	fib = Memo(func(n int) int {
		calls++
		if n < 2 {
			return n
		}
		return fib(n-1) + fib(n-2)
	})
	fmt.Println(fib(50), calls)
	var gr Graph[string]
	gr.Link("a", "b", 7).Link("a", "c", 3).Link("c", "b", 1).Link("b", "d", 2).Link("a", "c", 1)
	fmt.Println(gr.Dijkstra("a"), gr.edges["a"]["c"])
	var em Emitter[Pair[string, int]]
	total := 0
	off := em.On("add", func(p Pair[string, int]) error { total += p.Second; return nil })
	em.On("add", func(p Pair[string, int]) error { return fmt.Errorf("bad %s", p.First) })
	em.On("add", func(Pair[string, int]) error { return errors.ErrUnsupported })
	err := em.Emit("add", Pair[string, int]{"x", 5})
	off()
	fmt.Printf("%q %v %d %v\n", em.Emit("add", Pair[string, int]{Second: 9}).Error(), errors.Is(err, errors.ErrUnsupported), total, em.Emit("none", Pair[string, int]{}))
	c := config{Name: "n", Port: Some(80), Tags: Ptr([]string{"a"}), Extra: Pair[int, *string]{1, Ptr("s")}}
	js, err := json.Marshal(c)
	fmt.Println(string(js), err)
	var d config
	err = json.Unmarshal([]byte(`{"port":null,"debug":true,"Extra":{"First":7,"Second":"q"}}`), &d)
	fmt.Println(d.Port, d.Debug, d.Tags == nil, *d.Extra.Second, err)
	err = json.Unmarshal([]byte(`{"port":"x"}`), &d)
	fmt.Println(err)
	fmt.Printf("%T %T %T %v\n", o, gr, Pair[Celsius, []IDs]{}, Pair[string, any]{"k", nil})
	chunks := slices.Collect(slices.Chunk(ids, 4))
	i, found := slices.BinarySearchFunc(words, "bean", strings.Compare)
	fmt.Println(chunks, i, found, slices.MaxFunc(words, func(a, b string) int { return len(a) - len(b) }), slices.Index(ids, 4), slices.Compact([]int{1, 1, 2, 1}), slices.Insert(ids, 1, 9, 9), slices.Repeat([]int{0}, 3))
	next, stop := iter.Pull(slices.Values(words))
	w1, _ := next()
	w2, _ := next()
	stop()
	_, more := next()
	fmt.Println(w1, w2, more)
}
