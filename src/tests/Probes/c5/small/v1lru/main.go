package main

import (
	"container/list"
	"errors"
	"fmt"
	"sort"
	"strings"
)

type entry[K comparable, V any] struct {
	key K
	val V
}

type LRU[K comparable, V any] struct {
	cap     int
	order   *list.List
	items   map[K]*list.Element
	OnEvict func(K, V)
}

func New[K comparable, V any](cap int, opts ...func(*LRU[K, V])) *LRU[K, V] {
	c := &LRU[K, V]{cap: cap, order: list.New(), items: make(map[K]*list.Element, cap)}
	for _, o := range opts {
		o(c)
	}
	return c
}

func WithEvict[K comparable, V any](f func(K, V)) func(*LRU[K, V]) {
	return func(c *LRU[K, V]) { c.OnEvict = f }
}

func (c *LRU[K, V]) Get(k K) (v V, ok bool) {
	if e, hit := c.items[k]; hit {
		c.order.MoveToFront(e)
		return e.Value.(*entry[K, V]).val, true
	}
	return
}

func (c *LRU[K, V]) Put(k K, v V) {
	if e, hit := c.items[k]; hit {
		e.Value.(*entry[K, V]).val = v
		c.order.MoveToFront(e)
		return
	}
	c.items[k] = c.order.PushFront(&entry[K, V]{k, v})
	if c.order.Len() > c.cap {
		last := c.order.Back()
		en := c.order.Remove(last).(*entry[K, V])
		delete(c.items, en.key)
		if c.OnEvict != nil {
			c.OnEvict(en.key, en.val)
		}
	}
}

func (c *LRU[K, V]) All() func(func(K, V) bool) {
	return func(yield func(K, V) bool) {
		for e := c.order.Front(); e != nil; e = e.Next() {
			en := e.Value.(*entry[K, V])
			if !yield(en.key, en.val) {
				return
			}
		}
	}
}

type point struct{ X, Y int }

type ErrMissing struct{ Key any }

func (e ErrMissing) Error() string { return fmt.Sprintf("missing %v", e.Key) }

var ErrBase = errors.New("base")

func find[K comparable, V any](c *LRU[K, V], k K) (V, error) {
	v, ok := c.Get(k)
	if !ok {
		return v, fmt.Errorf("find: %w", errors.Join(ErrMissing{k}, ErrBase))
	}
	return v, nil
}

func main() {
	var log []string
	c := New(2, WithEvict(func(k point, v []string) { log = append(log, fmt.Sprint(k, v)) }))
	c.Put(point{1, 2}, []string{"a"})
	c.Put(point{3, 4}, nil)
	if v, ok := c.Get(point{1, 2}); ok {
		v[0] = "z"
	}
	c.Put(point{5, 6}, []string{"b", "c"})
	for k, v := range c.All() {
		fmt.Printf("%+v %q %d\n", k, v, len(v))
	}
	_, err := find(c, point{3, 4})
	var m ErrMissing
	fmt.Println(err, errors.Is(err, ErrBase), errors.As(err, &m), m.Key.(point).Y)
	fmt.Println(strings.Join(log, ";"))
	d := New[string, [3]int](3)
	arr := [3]int{1, 2, 3}
	d.Put("x", arr)
	arr[0] = 100
	got, _ := d.Get("x")
	got[1] = 50
	again, _ := d.Get("x")
	fmt.Println(arr, got, again)
	keys := []string{}
	for k := range d.items {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Printf("%v %T %T\n", keys, d, c.OnEvict)
	for k := range c.All() {
		fmt.Println("first", k)
		break
	}
}
