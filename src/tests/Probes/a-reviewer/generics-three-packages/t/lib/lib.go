// Package lib is the generic library of the two-package generics probe.
package lib

import (
	"cmp"
	"errors"
	"fmt"
	"iter"
	"slices"
	"sort"
	"strings"
)

// ---- lib's own types ----

type ID int

func (i ID) String() string  { return fmt.Sprintf("id%d", int(i)) }
func (i ID) Equal(o ID) bool { return i%10 == o%10 }

type Point struct{ X, Y int }

func (p Point) String() string { return fmt.Sprintf("<%d,%d>", p.X, p.Y) }
func (p Point) Label() string  { return fmt.Sprintf("point%d", p.X+p.Y) }

type Base struct {
	Name string
	hits int
}

func (b *Base) Hit() int      { b.hits++; return b.hits }
func (b Base) Label() string  { return "base:" + b.Name }
func (b Base) Hits() int      { return b.hits }
func (b Base) String() string { return fmt.Sprintf("B(%s %d)", b.Name, b.hits) }

type Grid struct {
	Cells [2]int
	N     int
}

type Handler func(int) int

func (h Handler) String() string { return fmt.Sprintf("handler%d", h(1)) }

// ---- constraints ----

type Number interface {
	~int | ~int64 | ~float64 | ~uint8
}

type Stringer interface{ String() string }

type Labeled interface{ Label() string }

type StringerInt interface {
	~int
	String() string
}

type Setter[T any] interface {
	*T
	Set(string)
}

type Eq[T any] interface{ Equal(T) bool }

type Container[T any] interface {
	Push(T)
	Len() int
}

type Source[T any] interface {
	Next() (T, bool)
	Rest() int
}

// ---- functions ----

func Zero[T any]() T                       { var z T; return z }
func Ptr[T any](v T) *T                    { return &v }
func Swap[T any](a, b *T)                  { *a, *b = *b, *a }
func Ident[T any](v T) T                   { return v }
func Equal[T comparable](a, b T) bool      { return a == b }
func IsZero[T comparable](v T) bool        { var z T; return v == z }
func PairOf[T, U any](a T, b U) Pair[T, U] { return Pair[T, U]{a, b} }
func First[T, U any](p Pair[T, U]) T       { return p.First }

func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func Filter[T any](xs []T, keep func(T) bool) (out []T) {
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return
}

func Reduce[T, A any](xs []T, acc A, f func(A, T) A) A {
	for _, x := range xs {
		acc = f(acc, x)
	}
	return acc
}

func Index[T comparable](xs []T, v T) int {
	for i, x := range xs {
		if x == v {
			return i
		}
	}
	return -1
}

func Uniq[T comparable](xs ...T) []T {
	seen := Set[T]{}
	var out []T
	for _, x := range xs {
		if seen.Add(x) {
			out = append(out, x)
		}
	}
	return out
}

func Group[T any, K comparable](xs []T, key func(T) K) map[K][]T {
	m := map[K][]T{}
	for _, x := range xs {
		k := key(x)
		m[k] = append(m[k], x)
	}
	return m
}

func Max[T cmp.Ordered](a T, rest ...T) T {
	m := a
	for _, r := range rest {
		if r > m {
			m = r
		}
	}
	return m
}

func Min[T cmp.Ordered](a, b T) T {
	if b < a {
		return b
	}
	return a
}

func Sorted[T cmp.Ordered](xs []T) []T {
	out := append([]T(nil), xs...)
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func SortBy[T any, K cmp.Ordered](xs []T, key func(T) K) []T {
	out := slices.Clone(xs)
	slices.SortStableFunc(out, func(a, b T) int { return cmp.Compare(key(a), key(b)) })
	return out
}

func Sum[T Number](xs ...T) T {
	var s T
	for _, x := range xs {
		s += x
	}
	return s
}

func Convert[T, U Number](x T) U        { return U(x) }
func Scale[T Number](x T, by float64) T { return T(float64(x) * by) }

func Counter[T Number](step T) func() T {
	var n T
	return func() T { n += step; return n }
}

func Join[T Stringer](xs ...T) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = x.String()
	}
	return strings.Join(parts, "+")
}

func Labels[T Labeled](xs ...T) string {
	var sb strings.Builder
	for _, x := range xs {
		sb.WriteString("[" + x.Label() + "]")
	}
	return sb.String()
}

func Tag[T StringerInt](v T) string { return v.String() + "/" + fmt.Sprint(int(v)+1) }

func Clone[S ~[]E, E any](s S) S { return append(S(nil), s...) }

func Last[S ~[]E, E any](s S) (e E, ok bool) {
	if len(s) == 0 {
		return
	}
	return s[len(s)-1], true
}

func SortedKeys[M ~map[K]V, K cmp.Ordered, V any](m M) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func Apply[T any](v T, fs ...func(T) T) T {
	for _, f := range fs {
		v = f(v)
	}
	return v
}

func Compose[A, B, C any](f func(A) B, g func(B) C) func(A) C { return func(a A) C { return g(f(a)) } }

func Memo[K comparable, V any](f func(K) V) (func(K) V, func() int) {
	c := newCache[K, V]()
	return func(k K) V {
		if v, ok := c.get(k); ok {
			return v
		}
		v := f(k)
		c.put(k, v)
		return v
	}, func() int { return c.misses }
}

func Safe[T any](f func() T) (v T, err error) {
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("recovered %v", e)
		}
	}()
	return f(), nil
}

func Must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

var ErrEmpty = errors.New("lib: empty")

func Describe[T any](v T) string {
	switch x := any(v).(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int %d", x+1)
	case string:
		return "string " + x
	case Labeled:
		return "labeled " + x.Label()
	case fmt.Stringer:
		return "stringer " + x.String()
	case error:
		return "error " + x.Error()
	case T:
		return fmt.Sprintf("T %v", x)
	}
	return "other"
}

func Zip[T, U any](xs []T, ys []U) []Pair[T, U] {
	n := min(len(xs), len(ys))
	out := make([]Pair[T, U], n)
	for i := range n {
		out[i] = PairOf(xs[i], ys[i])
	}
	return out
}

func Repeat[T any](v T, n int) []T {
	out := make([]T, n)
	for i := range out {
		out[i] = v
	}
	return out
}

func Make[T any, PT Setter[T]](s string) T {
	var v T
	PT(&v).Set(s)
	return v
}

func IndexEq[T Eq[T]](xs []T, v T) int {
	for i, x := range xs {
		if x.Equal(v) {
			return i
		}
	}
	return -1
}

func Collect[T any](seq iter.Seq[T]) (out []T) {
	for v := range seq {
		out = append(out, v)
	}
	return
}

// From returns a generic interface over an unexported generic type.
func From[T any](vs ...T) Source[T] { return &sliceSource[T]{vs: vs} }

// NewContainer returns one of two generic types behind a generic interface.
func NewContainer[T any](list bool) Container[T] {
	if list {
		return &List[T]{}
	}
	return &Stack[T]{}
}

func Fill[T any](c Container[T], vs ...T) int {
	for _, v := range vs {
		c.Push(v)
	}
	return c.Len()
}

// ---- unexported helpers ----

type sliceSource[T any] struct {
	vs []T
	i  int
}

func (s *sliceSource[T]) Next() (v T, ok bool) {
	if s.i >= len(s.vs) {
		return
	}
	v, ok = s.vs[s.i], true
	s.i++
	return
}

func (s *sliceSource[T]) Rest() int { return len(s.vs) - s.i }

type cache[K comparable, V any] struct {
	m      map[K]V
	misses int
}

func newCache[K comparable, V any]() *cache[K, V] { return &cache[K, V]{m: map[K]V{}} }
func (c *cache[K, V]) get(k K) (V, bool)          { v, ok := c.m[k]; return v, ok }
func (c *cache[K, V]) put(k K, v V)               { c.misses++; c.m[k] = v }

type node[T any] struct {
	val  T
	next *node[T]
}

// ---- types ----

type Pair[T, U any] struct {
	First  T
	Second U
}

func (p Pair[T, U]) Swap() Pair[U, T] { return Pair[U, T]{p.Second, p.First} }
func (p *Pair[T, U]) SetFirst(v T)    { p.First = v }
func (p Pair[T, U]) Both() (T, U)     { return p.First, p.Second }

type Twin[T any] = Pair[T, T]

func MakeTwin[T any](v T) Twin[T] { return Twin[T]{v, v} }

type Box[T any] struct {
	Tag  string
	v    T
	hist []T
	m    map[string]T
	f    func(T) T
}

func NewBox[T any](v T) *Box[T]             { return &Box[T]{v: v, m: map[string]T{}} }
func (b Box[T]) Get() T                     { return b.v }
func (b *Box[T]) Set(v T)                   { b.hist = append(b.hist, b.v); b.v = v }
func (b *Box[T]) Put(k string, v T) *Box[T] { b.m[k] = v; return b }
func (b *Box[T]) Lookup(k string) (T, bool) { v, ok := b.m[k]; return v, ok }
func (b Box[T]) History() []T               { return b.hist }
func (b *Box[T]) OnRun(f func(T) T)         { b.f = f }
func (b *Box[T]) Run() T {
	if b.f == nil {
		return b.v
	}
	return b.f(b.v)
}
func (b *Box[T]) Update(fs ...func(T) T) T {
	b.Set(Apply(b.v, fs...))
	return b.v
}

type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v T)  { s.items = append(s.items, v) }
func (s Stack[T]) Len() int   { return len(s.items) }
func (s Stack[T]) Items() []T { return s.items }
func (s Stack[T]) Peek() T    { return s.items[len(s.items)-1] }
func (s *Stack[T]) Pop() (v T, ok bool) {
	if len(s.items) == 0 {
		return
	}
	v, s.items = s.items[len(s.items)-1], s.items[:len(s.items)-1]
	return v, true
}
func (s *Stack[T]) PushAll(vs ...T) *Stack[T] {
	for _, v := range vs {
		s.Push(v)
	}
	return s
}

type List[T any] struct {
	head *node[T]
	n    int
}

func (l *List[T]) Push(v T) { l.head = &node[T]{v, l.head}; l.n++ }
func (l *List[T]) Len() int { return l.n }
func (l *List[T]) All() (out []T) {
	for n := l.head; n != nil; n = n.next {
		out = append(out, n.val)
	}
	return
}
func (l *List[T]) Iter() iter.Seq[T] {
	return func(yield func(T) bool) {
		for n := l.head; n != nil; n = n.next {
			if !yield(n.val) {
				return
			}
		}
	}
}

type Set[K comparable] map[K]struct{}

func (s Set[K]) Add(k K) bool {
	_, had := s[k]
	s[k] = struct{}{}
	return !had
}
func (s Set[K]) Has(k K) bool { _, ok := s[k]; return ok }

type Table[K comparable, V any] struct {
	m    map[K]V
	keys []K
}

func NewTable[K comparable, V any]() *Table[K, V] { return &Table[K, V]{m: map[K]V{}} }
func (t *Table[K, V]) Put(k K, v V) {
	if _, ok := t.m[k]; !ok {
		t.keys = append(t.keys, k)
	}
	t.m[k] = v
}
func (t *Table[K, V]) Get(k K) (V, bool) { v, ok := t.m[k]; return v, ok }
func (t *Table[K, V]) Or(k K, def V) V {
	if v, ok := t.m[k]; ok {
		return v
	}
	return def
}
func (t *Table[K, V]) Keys() []K { return t.keys }
func (t *Table[K, V]) Each(f func(K, V)) {
	for _, k := range t.keys {
		f(k, t.m[k])
	}
}
func (t *Table[K, V]) Pairs() []Pair[K, V] {
	var out []Pair[K, V]
	t.Each(func(k K, v V) { out = append(out, PairOf(k, v)) })
	return out
}

type Opt[T any] struct {
	v  T
	ok bool
}

func Some[T any](v T) Opt[T]  { return Opt[T]{v, true} }
func None[T any]() Opt[T]     { return Opt[T]{} }
func (o Opt[T]) IsSome() bool { return o.ok }
func (o Opt[T]) OrElse(d T) T {
	if o.ok {
		return o.v
	}
	return d
}
func (o Opt[T]) Then(f func(T) T) Opt[T] {
	if !o.ok {
		return o
	}
	return Some(f(o.v))
}
func (o Opt[T]) Unwrap() (T, error) {
	if !o.ok {
		return o.v, ErrEmpty
	}
	return o.v, nil
}

type Tree[T cmp.Ordered] struct {
	left, right *Tree[T]
	v           T
}

func (t *Tree[T]) Insert(v T) *Tree[T] {
	if t == nil {
		return &Tree[T]{v: v}
	}
	if v < t.v {
		t.left = t.left.Insert(v)
	} else {
		t.right = t.right.Insert(v)
	}
	return t
}
func (t *Tree[T]) Walk(f func(T)) {
	if t == nil {
		return
	}
	t.left.Walk(f)
	f(t.v)
	t.right.Walk(f)
}

type Named[T Stringer] struct{ V T }

func (n Named[T]) Title() string { return "<" + n.V.String() + ">" }

type Holder[T Labeled] struct {
	V    T
	seen int
}

func (h *Holder[T]) Show() string { h.seen++; return fmt.Sprint(h.V.Label(), "#", h.seen) }

type Num[T Number] struct{ V T }

func (n Num[T]) Plus(o Num[T]) Num[T] { return Num[T]{n.V + o.V} }
func (n *Num[T]) Inc()                { n.V++ }
func (n Num[T]) As() float64          { return float64(n.V) }

type Fn[T any] func(T) T

func (f Fn[T]) Twice() Fn[T] { return func(v T) T { return f(f(v)) } }

type Vec[T Number] []T

func (v Vec[T]) Sum() T { return Sum(v...) }
func (v Vec[T]) Map(f func(T) T) Vec[T] {
	out := make(Vec[T], len(v))
	for i, x := range v {
		out[i] = f(x)
	}
	return out
}

type Dict[K comparable, V any] map[K]V

func (d Dict[K, V]) Has(k K) bool { _, ok := d[k]; return ok }
func (d Dict[K, V]) Size() int    { return len(d) }
