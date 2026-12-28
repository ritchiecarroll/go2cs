package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"EmbeddedGenericPromotion/lib"
)

// cache is a GENERIC struct that embeds another package's struct by value, stamp one that embeds a pointer.
type cache[K comparable, V any] struct {
	sync.RWMutex
	m map[K]V
}

// byPointer and layered reach cache's mutex, by a pointer and by a value.
type byPointer[T any] struct{ *cache[string, T] }

type layered[V any, K comparable] struct {
	n int
	cache[K, V]
}

// nearer reaches Lock at depth 2 through lib.Guard, and at depth 4 through layered.
type nearer struct {
	lib.Guard
	layered[int, string]
}

type stamp[T any] struct {
	*strings.Builder
	v T
}

type timed[T any] struct {
	time.Time
	v T
}

type lister[T any] interface {
	List(prefix string) ([]T, error)
	Get(i int) (T, error)
}

type adder[T any] interface{ Add(v T) }

// keyed gives another package's generic struct its second parameter.
type keyed[K comparable, V any] struct {
	lib.Indexer[V]
	key K
}

// nested reaches it through keyed, whose parameters it gives in the other order; closed is not generic itself.
type nested[K any, V comparable] struct{ keyed[V, K] }

type closed struct{ keyed[string, int] }

// kinds repeats the constraint of the struct it embeds.
type kinds[O lib.Object] struct{ lib.Kinds[O] }

// guarded declares its own Get, and names its type parameter its own way there.
type guarded[T any] struct{ *lib.Indexer[T] }

func (g guarded[E]) Get(i int) (item E, err error) {
	if i > 0 {
		return item, fmt.Errorf("guarded %d", i)
	}
	return g.Indexer.Get(i)
}

func (c *cache[K, V]) get(k K) V {
	c.RLock()
	defer c.RUnlock()
	return c.m[k]
}

func all[T any](v any) string {
	l, ok := v.(lister[T])
	_, adds := v.(adder[T])
	if !ok {
		return fmt.Sprint("no lister ", adds)
	}
	items, _ := l.List("")
	first, err := l.Get(0)
	_, err2 := l.Get(9)
	return fmt.Sprint(items, first, err, err2, adds)
}

func held(m interface {
	TryLock() bool
	Unlock()
}) bool {
	if !m.TryLock() {
		return true
	}
	m.Unlock()
	return false
}

func genericStructs() {
	c := &cache[string, int]{m: map[string]int{"a": 1}}
	l, ok := any(c).(sync.Locker)
	_, value := any(*c).(sync.Locker)
	l.Lock()
	fmt.Println(ok, value, c.TryRLock())
	l.Unlock()
	var static sync.Locker = c
	static.Lock()
	static.Unlock()
	fmt.Println(c.get("a"), held(c), held(&c.RWMutex))

	lay := &layered[int, string]{}
	for i, l := range []sync.Locker{c, byPointer[int]{c}, &byPointer[int]{c}, lay, sync.NewCond(lay).L} {
		l.Lock()
		fmt.Print(i, held(c), held(lay), " ")
		l.Unlock()
	}
	fmt.Println()
	_, pointer := any(byPointer[int]{c}).(sync.Locker)
	_, value = any(*lay).(sync.Locker)
	fmt.Println(pointer, value)
	near := &nearer{}
	if l, ok := any(near).(sync.Locker); ok {
		l.Lock()
	}
	fmt.Println(held(&near.Guard), held(&near.layered))
	b := stamp[int]{&strings.Builder{}, 1}
	b.WriteString("text")
	var direct fmt.Stringer = b
	s, ok := any(b).(fmt.Stringer)
	fmt.Println(ok, s, b, direct.String())
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	fmt.Println(timed[string]{when, "v"}, &timed[int]{when, 1})
	for _, v := range []any{timed[string]{when, "v"}, &timed[int]{when, 1}, []timed[bool]{{when, true}}} {
		text, err := json.Marshal(v)
		fmt.Println(string(text), err)
	}
	var back timed[string]
	fmt.Println(json.Unmarshal([]byte(`"2020-02-29T00:00:00Z"`), &back), back.Year(), back.Equal(when))

	fmt.Println(all[int](keyed[string, int]{lib.New("k", 1, 2), "key"}), all[string](keyed[string, int]{}))
	fmt.Println(all[int](&keyed[string, int]{lib.New("k", 3), "key"}))
	fmt.Println(all[string](nested[string, int]{keyed[int, string]{lib.New("n", "x"), 4}}))
	fmt.Println(all[int](&closed{keyed[string, int]{lib.New("c", 5), "key"}}))
	var ints lister[int] = keyed[string, int]{lib.New("static", 6, 7), "key"}
	var texts lister[string] = &nested[string, int]{keyed[int, string]{lib.New("static", "t"), 4}}
	fmt.Println(all[int](ints), all[string](texts))
	g := lib.New("g", 1.5)
	fmt.Println(all[float64](guarded[float64]{&g}))

	var add adder[string] = &nested[string, int]{}
	add.Add("added")
	fmt.Println(all[string](add))

	_, ok = any(kinds[*Pod]{lib.NewKinds(&Pod{Name: "p"})}).(KindLister)
	fmt.Println(ok)

	counted := indexes{&base[string, lib.Indexer[int]]{}}
	for _, h := range []hitter{counted, &counted} {
		h.Hit()
		fmt.Println(h.Hits(), counted.count.Load())
	}
}

// indexes reaches hits through a pointer to a generic struct, whose type argument is another package's.
type hits struct{ count atomic.Int64 }

func (h *hits) Hit()        { h.count.Add(1) }
func (h *hits) Hits() int64 { return h.count.Load() }

type base[K comparable, V any] struct {
	hits
	m map[K]V
}

type indexes struct {
	*base[string, lib.Indexer[int]]
}

type hitter interface {
	Hit()
	Hits() int64
}
