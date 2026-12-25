package main

import (
	"cmp"
	"container/heap"
	"container/list"
	"errors"
	"fmt"
	"iter"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

type Ordered interface {
	~int | ~int64 | ~float64 | ~string
}
type Tree[K Ordered, V any] struct {
	root *tnode[K, V]
	size int
}
type tnode[K Ordered, V any] struct {
	k    K
	v    V
	l, r *tnode[K, V]
}

func (t *Tree[K, V]) Put(k K, v V) {
	p := &t.root
	for *p != nil {
		switch {
		case k < (*p).k:
			p = &(*p).l
		case k > (*p).k:
			p = &(*p).r
		default:
			(*p).v = v
			return
		}
	}
	*p = &tnode[K, V]{k: k, v: v}
	t.size++
}
func (t *Tree[K, V]) Walk(f func(K, V)) {
	var w func(*tnode[K, V])
	w = func(n *tnode[K, V]) {
		if n != nil {
			w(n.l)
			f(n.k, n.v)
			w(n.r)
		}
	}
	w(t.root)
}

type PQ[T any] struct {
	items []T
	less  func(a, b T) bool
}

func (p PQ[T]) Len() int           { return len(p.items) }
func (p PQ[T]) Less(i, j int) bool { return p.less(p.items[i], p.items[j]) }
func (p PQ[T]) Swap(i, j int)      { p.items[i], p.items[j] = p.items[j], p.items[i] }
func (p *PQ[T]) Push(x any)        { p.items = append(p.items, x.(T)) }
func (p *PQ[T]) Pop() any {
	n := len(p.items) - 1
	x := p.items[n]
	p.items = p.items[:n]
	return x
}

type Option[T any] struct {
	v  T
	ok bool
}

func Some[T any](v T) Option[T] { return Option[T]{v, true} }
func None[T any]() Option[T]    { return Option[T]{} }
func (o Option[T]) String() string {
	if !o.ok {
		return "None"
	}
	return fmt.Sprintf("Some(%v)", o.v)
}
func Then[T, U any](o Option[T], f func(T) Option[U]) Option[U] {
	if !o.ok {
		return None[U]()
	}
	return f(o.v)
}

type Cache[K comparable, V any] struct {
	max  int
	ll   *list.List
	m    map[K]*list.Element
	evict func(K, V)
}
type entry[K comparable, V any] struct {
	k K
	v V
}

func (c *Cache[K, V]) Put(k K, v V) {
	if c.m == nil {
		c.m, c.ll = map[K]*list.Element{}, list.New()
	}
	if e, ok := c.m[k]; ok {
		e.Value.(*entry[K, V]).v = v
		c.ll.MoveToFront(e)
		return
	}
	c.m[k] = c.ll.PushFront(&entry[K, V]{k, v})
	if c.ll.Len() > c.max {
		b := c.ll.Back()
		e := c.ll.Remove(b).(*entry[K, V])
		delete(c.m, e.k)
		if c.evict != nil {
			c.evict(e.k, e.v)
		}
	}
}
func (c *Cache[K, V]) Get(k K) (v V, ok bool) {
	if e, hit := c.m[k]; hit {
		c.ll.MoveToFront(e)
		return e.Value.(*entry[K, V]).v, true
	}
	return
}

type Numeric interface {
	~int | ~uint8 | ~float32 | ~float64
}

func Avg[T Numeric](v ...T) float64 {
	var s T
	for _, x := range v {
		s += x
	}
	return float64(s) / float64(len(v))
}
func Abs[T ~int | ~float64](x T) T {
	if x < 0 {
		return -x
	}
	return x
}
func Clamp[T cmp.Ordered](x, lo, hi T) T { return max(lo, min(x, hi)) }
func Group[K comparable, T any](s []T, f func(T) K) map[K][]T {
	m := make(map[K][]T)
	for _, x := range s {
		m[f(x)] = append(m[f(x)], x)
	}
	return m
}
func Zip[A, B any](a []A, b []B) iter.Seq2[A, B] {
	return func(y func(A, B) bool) {
		for i := range min(len(a), len(b)) {
			if !y(a[i], b[i]) {
				return
			}
		}
	}
}
func Must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
func Memo[K comparable, V any](f func(K) V) func(K) V {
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
func Cast[T any](v any) (T, error) {
	if t, ok := v.(T); ok {
		return t, nil
	}
	var z T
	return z, fmt.Errorf("cannot cast %T to %T", v, z)
}
func Parse[T int | float64 | bool | string](s string) (T, error) {
	var t T
	switch p := any(&t).(type) {
	case *int:
		v, err := strconv.Atoi(s)
		*p = v
		return t, err
	case *float64:
		v, err := strconv.ParseFloat(s, 64)
		*p = v
		return t, err
	case *string:
		*p = s
	case *bool:
		*p = s == "true"
	}
	return t, nil
}

type Stringish interface{ ~string | ~[]byte }

func Up[S Stringish](s S) string { return strings.ToUpper(string(s)) }
func Len[S Stringish](s S) (n int) {
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' {
			n++
		}
	}
	return
}

type Node[T any] interface {
	comparable
	Next() T
}
type State int

func (s State) Next() State { return (s + 1) % 3 }
func Cycle[T Node[T]](s T) (n int) {
	for x := s.Next(); x != s; x = x.Next() {
		n++
	}
	return n + 1
}

type Event[T any] struct{ subs []func(T) }

func (e *Event[T]) On(f func(T))  { e.subs = append(e.subs, f) }
func (e *Event[T]) Fire(v T)      { for _, f := range e.subs { f(v) } }

type Pair[A, B any] struct {
	A A
	B B
}

func MkPair[A, B any](a A, b B) Pair[A, B]    { return Pair[A, B]{a, b} }
func (p Pair[A, B]) Swap() Pair[B, A]         { return Pair[B, A]{p.B, p.A} }

type Shape interface{ Area() float64 }
type Sq float64

func (s Sq) Area() float64 { return float64(s * s) }
func Total[S ~[]E, E Shape](s S) (t float64) {
	for _, x := range s {
		t += x.Area()
	}
	return
}

type ErrT[T any] struct{ v T }

func (e *ErrT[T]) Error() string { return fmt.Sprintf("errT %v", e.v) }
func Find[E error](err error) (E, bool) { var e E; ok := errors.As(err, &e); return e, ok }

type ID[T any] string
type U struct{}

func main() {
	t := &Tree[string, int]{}
	for i, s := range strings.Fields("m c x a d m") {
		t.Put(s, i)
	}
	t.Walk(func(k string, v int) { fmt.Print(k, v, " ") })
	fmt.Println(t.size)
	pq := &PQ[Pair[string, int]]{less: func(a, b Pair[string, int]) bool { return a.B > b.B }}
	for i, s := range []string{"a", "b", "c"} {
		heap.Push(pq, MkPair(s, (i*7)%5))
	}
	for pq.Len() > 0 {
		fmt.Print(heap.Pop(pq), " ")
	}
	fmt.Println()
	half := func(i int) Option[float64] {
		if i%2 != 0 {
			return None[float64]()
		}
		return Some(float64(i) / 4)
	}
	fmt.Println(Then(Some(6), half), Then(Some(3), half), Then(None[int](), half), Some([]string{"x"}), Some[any](nil), Some[error](nil))
	c := Cache[string, int]{max: 2, evict: func(k string, v int) { fmt.Print("evict ", k, v, " ") }}
	c.Put("a", 1)
	c.Put("b", 2)
	c.Get("a")
	c.Put("c", 3)
	_, ok := c.Get("b")
	v, ok2 := c.Get("a")
	fmt.Println(ok, v, ok2)
	fmt.Println(Avg(1, 2, 4), Avg[uint8](200, 100), Avg(float32(0.5), 1), Abs(-3), Abs(-2.5), Clamp(15, 0, 10), Clamp("m", "n", "z"), Clamp(-1.5, -1, 1))
	fmt.Println(Group([]int{1, 2, 3, 4, 5}, func(i int) bool { return i%2 == 0 }), Group([]string{"a", "bb", "cc"}, func(s string) int { return len(s) }))
	for a, b := range Zip([]int{1, 2, 3}, []string{"x", "y"}) {
		fmt.Print(a, b, " ")
	}
	fmt.Println(Must(strconv.Atoi("42")))
	calls := 0
	var fibm func(int) int
	fibm = Memo(func(n int) int {
		calls++
		if n < 2 {
			return n
		}
		return fibm(n-1) + fibm(n-2)
	})
	fmt.Println(fibm(50), calls)
	fmt.Println(Cast[int](3))
	fmt.Println(Cast[int]("s"))
	fmt.Println(Cast[error](errors.New("e")))
	fmt.Println(Cast[fmt.Stringer](Some(1)))
	fmt.Println(Cast[fmt.Stringer](1))
	fmt.Println(Cast[[]int](nil))
	fmt.Println(Parse[int]("12"))
	fmt.Println(Parse[float64]("1.5"))
	fmt.Println(Parse[bool]("true"))
	fmt.Println(Parse[string]("q"))
	fmt.Println(Parse[int]("z"))
	fmt.Println(Up("abc"), Up([]byte("d")), Len("a b"), Len([]byte(" z ")), Cycle(State(1)))
	var ev Event[string]
	sum := ""
	ev.On(func(s string) { sum += s })
	ev.On(func(s string) { sum += strings.ToUpper(s) })
	ev.Fire("x")
	ev.Fire("y")
	fmt.Println(sum, MkPair(1, "z").Swap(), MkPair(1, MkPair("a", 2.5)))
	fmt.Println(Total([]Sq{1, 2}), Total([]Shape{Sq(3)}))
	err := fmt.Errorf("w: %w", &ErrT[int]{4})
	e1, o1 := Find[*ErrT[int]](err)
	_, o2 := Find[*ErrT[string]](err)
	fmt.Println(e1, o1, o2)
	fmt.Printf("%T %T %v %T %+v %#v\n", ID[U]("a"), MkPair(1, U{}), ID[int]("b"), Some[ID[int]], Some(1).v, MkPair("a", 1))
	fmt.Println(reflect.TypeFor[Pair[int, string]](), reflect.TypeOf(t).Elem().Name(), slices.MaxFunc([]Pair[string, int]{{"a", 1}, {"b", 9}}, func(a, b Pair[string, int]) int { return cmp.Compare(a.B, b.B) }))
	defer func() { fmt.Println(recover()) }()
	Must(strconv.Atoi("bad"))
}
