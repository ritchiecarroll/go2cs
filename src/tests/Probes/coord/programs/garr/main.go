package main

import (
	"container/list"
	"errors"
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
)

type node[T any] struct {
	v          T
	next, prev *node[T]
}

type List[T any] struct {
	head, tail *node[T]
	n          int
}

func (l *List[T]) PushBack(v T) *node[T] {
	n := new(node[T])
	n.v = v
	if l.tail == nil {
		l.head, l.tail = n, n
	} else {
		n.prev, l.tail.next, l.tail = l.tail, n, n
	}
	l.n++
	return n
}

func (l *List[T]) PushFront(v T) { n := &node[T]{v: v, next: l.head}; l.head = n; l.n++ }

func (l *List[T]) PopFront() (v T, ok bool) {
	if l.head == nil {
		return
	}
	v, ok = l.head.v, true
	l.head = l.head.next
	l.n--
	return
}

func (l *List[T]) Front() (T, bool) {
	if l.head == nil {
		var zero T
		return zero, false
	}
	return l.head.v, true
}

func (l *List[T]) Each(f func(T) bool) {
	for n := l.head; n != nil; n = n.next {
		if !f(n.v) {
			return
		}
	}
}

type Stack[T any] struct{ s []T }

func (s *Stack[T]) Push(v T) { s.s = append(s.s, v) }

func (s *Stack[T]) Pop() (T, error) {
	if len(s.s) == 0 {
		var zero T
		return zero, errors.New("empty")
	}
	v := s.s[len(s.s)-1]
	s.s = s.s[:len(s.s)-1]
	return v, nil
}

func (s *Stack[T]) Peek() (v T, err error) {
	if len(s.s) == 0 {
		err = errors.New("empty")
		return
	}
	return s.s[len(s.s)-1], nil
}

type Cache[K comparable, V any] struct {
	mu    sync.Mutex
	m     map[K]*list.Element
	order *list.List
	size  int
}

type entry[K comparable, V any] struct {
	k K
	v V
}

func NewCache[K comparable, V any](size int) *Cache[K, V] {
	return &Cache[K, V]{m: make(map[K]*list.Element), order: list.New(), size: size}
}

func (c *Cache[K, V]) Get(k K) (value V, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, found := c.m[k]; found {
		c.order.MoveToFront(e)
		return e.Value.(*entry[K, V]).v, true
	}
	return
}

func (c *Cache[K, V]) Add(k K, v V) (evicted bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.m[k]; ok {
		e.Value.(*entry[K, V]).v = v
		return false
	}
	c.m[k] = c.order.PushFront(&entry[K, V]{k, v})
	if c.order.Len() > c.size {
		old := c.order.Back()
		c.order.Remove(old)
		delete(c.m, old.Value.(*entry[K, V]).k)
		return true
	}
	return false
}

func (c *Cache[K, V]) RemoveOldest() (k K, v V, ok bool) {
	if e := c.order.Back(); e != nil {
		c.order.Remove(e)
		kv := e.Value.(*entry[K, V])
		delete(c.m, kv.k)
		return kv.k, kv.v, true
	}
	return
}

type Set[T comparable] map[T]struct{}

func (s Set[T]) Add(v T)           { s[v] = struct{}{} }
func (s Set[T]) Has(v T) bool      { _, ok := s[v]; return ok }

type Map[K comparable, V any] struct{ m sync.Map }

func (m *Map[K, V]) Load(k K) (v V, ok bool) {
	x, ok := m.m.Load(k)
	if !ok {
		return v, false
	}
	return x.(V), true
}

func (m *Map[K, V]) Store(k K, v V) { m.m.Store(k, v) }

type Plain[K comparable, V any] struct{ m map[K]V }

func (p *Plain[K, V]) Get(k K) (V, bool) { v, ok := p.m[k]; return v, ok }
func (p *Plain[K, V]) Or(k K, d V) V {
	if v, ok := p.m[k]; ok {
		return v
	}
	return d
}

type Option[T any] struct {
	v  T
	ok bool
}

func Some[T any](v T) Option[T] { return Option[T]{v, true} }
func None[T any]() Option[T]    { return Option[T]{} }
func (o Option[T]) Get() (T, bool) { return o.v, o.ok }
func (o Option[T]) OrElse(d T) T {
	if o.ok {
		return o.v
	}
	return d
}

type Atomic[T any] struct{ p atomic.Pointer[T] }

func (a *Atomic[T]) Store(v T) { a.p.Store(&v) }
func (a *Atomic[T]) Load() (v T) {
	if p := a.p.Load(); p != nil {
		v = *p
	}
	return
}

type Queue[T any] struct {
	buf        []T
	head, size int
}

func (q *Queue[T]) Push(v T) {
	if q.size == len(q.buf) {
		buf := make([]T, 2*len(q.buf)+2)
		for i := 0; i < q.size; i++ {
			buf[i] = q.buf[(q.head+i)%len(q.buf)]
		}
		q.buf, q.head = buf, 0
	}
	q.buf[(q.head+q.size)%len(q.buf)] = v
	q.size++
}

func (q *Queue[T]) Pop() (v T) {
	var zero T
	v = q.buf[q.head]
	q.buf[q.head] = zero
	q.head = (q.head + 1) % len(q.buf)
	q.size--
	return v
}

func Filter[T any](s []T, f func(T) bool) (out []T) {
	for _, v := range s {
		if f(v) {
			out = append(out, v)
		}
	}
	return
}

func MapSlice[T, R any](s []T, f func(T) R) []R {
	out := make([]R, len(s))
	for i, v := range s {
		out[i] = f(v)
	}
	return out
}

func First[T any](s []T, f func(T) bool) (T, bool) {
	for _, v := range s {
		if f(v) {
			return v, true
		}
	}
	var zero T
	return zero, false
}

func Ptr[T any](v T) *T { return &v }

func Deref[T any](p *T) (v T) {
	if p != nil {
		v = *p
	}
	return
}

func Must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func Try[T any](f func() (T, error)) (v T, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("caught %v", r)
		}
	}()
	return f()
}

type A = [2]int

func step(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s PANIC %.60v\n", name, r)
		}
	}()
	fmt.Print(name, " ")
	f()
}

func main() {
	a, b := A{1, 2}, A{3, 4}
	step("list", func() {
		var l List[A]
		l.PushBack(a)
		l.PushBack(b)
		l.PushFront(A{5, 6})
		v, ok := l.PopFront()
		l.Each(func(x A) bool { fmt.Print(x, " "); return true })
		f, fok := l.Front()
		fmt.Println(v, ok, f, fok, l.n)
	})
	step("listempty", func() {
		var l List[A]
		_, ok := l.PopFront()
		_, fok := l.Front()
		fmt.Println(ok, fok)
	})
	step("stack", func() {
		var s Stack[A]
		s.Push(a)
		s.Push(b)
		v, err := s.Pop()
		p, perr := s.Peek()
		s.Pop()
		_, e2 := s.Pop()
		_, e3 := s.Peek()
		fmt.Println(v, err, p, perr, e2, e3)
	})
	step("cache", func() {
		c := NewCache[string, A](2)
		c.Add("a", a)
		c.Add("b", b)
		v, ok := c.Get("a")
		_, miss := c.Get("x")
		ev := c.Add("c", A{7, 8})
		k, ov, rok := c.RemoveOldest()
		c.RemoveOldest()
		_, _, none := c.RemoveOldest()
		fmt.Println(v, ok, miss, ev, k, ov, rok, none)
	})
	step("cachekey", func() {
		c := NewCache[A, string](1)
		c.Add(a, "a")
		c.Add(b, "b")
		v, ok := c.Get(b)
		_, miss := c.Get(a)
		k, _, rok := c.RemoveOldest()
		fmt.Println(v, ok, miss, k, rok)
	})
	step("set", func() { s := Set[A]{}; s.Add(a); fmt.Println(s.Has(a), s.Has(b), len(s)) })
	step("syncmap", func() {
		var m Map[string, A]
		m.Store("a", a)
		v, ok := m.Load("a")
		_, miss := m.Load("b")
		fmt.Println(v, ok, miss)
	})
	step("plain", func() {
		p := Plain[string, A]{map[string]A{"a": a}}
		v, ok := p.Get("a")
		_, miss := p.Get("b")
		fmt.Println(v, ok, miss, p.Or("a", b), p.Or("b", b))
	})
	step("option", func() {
		s, n := Some(a), None[A]()
		v, ok := s.Get()
		_, nok := n.Get()
		fmt.Println(v, ok, nok, s.OrElse(b), n.OrElse(b))
	})
	step("atomic", func() { var x Atomic[A]; x.Store(a); fmt.Println(x.Load()) })
	step("queue", func() {
		var q Queue[A]
		for i := range 5 {
			q.Push(A{i, i})
		}
		fmt.Println(q.Pop(), q.Pop(), q.size)
	})
	step("funcs", func() {
		s := []A{a, b}
		f, ok := First(s, func(x A) bool { return x[0] == 3 })
		_, no := First(s, func(x A) bool { return false })
		fmt.Println(Filter(s, func(x A) bool { return x[1] == 2 }), MapSlice(s, func(x A) A { return A{x[1], x[0]} }), f, ok, no, *Ptr(a), Deref(&b), Must(a, nil))
	})
	step("try", func() {
		v, err := Try(func() (A, error) { return a, nil })
		_, e2 := Try(func() (A, error) { panic("p") })
		fmt.Println(v, err, e2)
	})
	step("sort", func() {
		s := []A{b, a}
		sort.Slice(s, func(i, j int) bool { return s[i][0] < s[j][0] })
		fmt.Println(s)
	})
}
