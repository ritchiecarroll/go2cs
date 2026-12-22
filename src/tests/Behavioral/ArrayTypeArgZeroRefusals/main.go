package main

// The zero value of a type parameter whose type argument is an unnamed array, where no array-dims companion carries
// the length: in a method of a generic type, or as a generic struct that holds the parameter. C# spells every [N]E as
// one array<E>, so that zero would be a length-0 array; the conversion panics by name where it is built instead of
// handing it on. A zero that Go builds and never shows refuses too (a stack's `var zero T` on a non-empty stack): the refusal cannot wait for a read without a test on every sized array's
// length read. Go prints the sized zeros. Each arm recovers and prints its panic up to the first colon after the
// prefix; the non-array arms and the forms that build no visible value (a blank or ok-guarded map miss) run as in Go.
// The last arm is not recovered: the program ends on it.

import (
	"fmt"
	"iter"
	"maps"
	"strings"
)

type Cell[T any] struct{ V T }

type Table[K comparable, T any] struct {
	m     map[K]T
	cells map[K]Cell[T]
}

func NewTable[K comparable, T any]() *Table[K, T] {
	return &Table[K, T]{m: map[K]T{}, cells: map[K]Cell[T]{}}
}

func (t *Table[K, T]) Put(k K, v T) {
	t.m[k] = v
	t.cells[k] = Cell[T]{v}
}

// A method's `var z T`.
func (t *Table[K, T]) Zero() T {
	var z T
	return z
}

// A method's comma-ok map miss, handed back. The map sizes it from an entry, or from the length recorded where it was made
// outside generic code; an empty map that generic code made has neither, and refuses.
func (t *Table[K, T]) Get(k K) (T, bool) {
	v, ok := t.m[k]
	return v, ok
}

// A method's miss of a map whose element is a struct holding T (the hunt's g27).
func (t *Table[K, T]) GetCell(k K) (T, bool) {
	c, ok := t.cells[k]
	return c.V, ok
}

// A method's named result.
func (t *Table[K, T]) Named() (v T) {
	return
}

// A method's blank named result, handed back by a naked return.
func (t *Table[K, T]) Blank() (_ T, n int) {
	n = 1
	return
}

// A method's new(T).
func (t *Table[K, T]) New() *T {
	return new(T)
}

// A method's new(T) that the next statement overwrites: Go never reads the zero, so nothing refuses.
func (t *Table[K, T]) Store(v T) *T {
	p := new(T)
	*p = v
	return p
}

// A method's address-taken `var z T`.
func (t *Table[K, T]) AddrZero() T {
	var z T
	p := &z
	return *p
}

// A method's named result whose address a deferred closure takes.
func (t *Table[K, T]) DeferNamed() (v T) {
	defer func() { _ = &v }()
	return
}

// A blank miss builds no visible value.
func (t *Table[K, T]) Has(k K) bool {
	_, ok := t.m[k]
	return ok
}

// An ok-guarded miss reads the value only when it is there.
func (t *Table[K, T]) Lookup(k K) string {
	if v, ok := t.m[k]; ok {
		return fmt.Sprint(v)
	}

	return "missing"
}

// A zero declared but read only when the stack is empty: Go never shows it on a non-empty stack, and the conversion
// refuses it where it is declared.
type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}

	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

// Named results that the first statement overwrites before anything reads them: no zero is built for them.
type Cache[K comparable, V any] struct{ m map[K]V }

func (c *Cache[K, V]) Get(k K) (v V, ok bool) {
	v, ok = c.m[k]
	return
}

// Elements made in generic code are zeros of T as well: `make([]T, n)` and an array of T. A function's companion sizes
// them. In a method nothing sizes or refuses them, so each is a length-0 array where Go's has 2 (Known issues); two arms
// pin that.
func fill[T any](n int) []T {
	return make([]T, n)
}

func (t *Table[K, T]) Fill(n int) []T {
	return make([]T, n)
}

// Four element forms that a function's companion does not reach either, so each T in them has length 0 where Go's has
// 2 (Known issues): an array of T in a struct declared in the function, a receive from a closed channel of arrays of T,
// a generic named array of T, and an element of a generic struct that holds T.
type pairOfT[T any] [2]T

func unreached[T any]() (inStruct, received [2]T, named pairOfT[T], cells []Cell[T]) {
	var s struct{ a [2]T }
	ch := make(chan [2]T)
	close(ch)
	var p pairOfT[T]
	return s.a, <-ch, p, make([]Cell[T], 1)
}

func (t *Table[K, T]) PairOf() [2]T {
	var a [2]T
	return a
}

// A receive from a closed channel that generic code made: the first value sent said the length. One never sent to
// refuses, and a range over it ends as in Go.
func drained[T any](values ...T) (T, bool) {
	ch := make(chan T, len(values))
	for _, v := range values {
		ch <- v
	}
	close(ch)
	n := 0
	for range ch {
		n++
	}
	if n != len(values) {
		panic("lost a value")
	}
	v, ok := <-ch
	return v, ok
}

func pairOf[T any]() [2]T {
	var a [2]T
	return a
}

func receive[T any](ch chan T) T { return <-ch }

func selected[T any](ch <-chan T) T {
	select {
	case v := <-ch:
		return v
	}
}

// An unexported generic function's struct zero, beside the companion its bare T carries.
func zeroCell[T any]() Cell[T] {
	var c Cell[T]
	return c
}

// An unexported generic function's address-taken `var z T`: its companion sizes the zero.
func addrZero[T any]() T {
	var z T
	p := &z
	return *p
}

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			text := fmt.Sprint(r)

			if i := strings.Index(text, " has no length"); i >= 0 {
				text = text[:i]
			}

			fmt.Printf("%s: panic: %s\n", name, text)
		}
	}()

	fmt.Printf("%s: %s\n", name, f())
}

func main() {
	t := NewTable[string, [2]int]()
	t.Put("a", [2]int{1, 2})
	s := NewTable[string, []string]()

	try("hit", func() string { v, ok := t.Get("a"); return fmt.Sprint(v, ok) })
	try("blank miss", func() string { return fmt.Sprint(t.Has("zz")) })
	try("ok-guarded miss", func() string { return t.Lookup("zz") })
	try("slice zero", func() string { return fmt.Sprint(s.Zero() == nil, len(s.Zero())) })
	try("slice miss", func() string { v, ok := s.Get("zz"); return fmt.Sprint(v == nil, ok) })
	try("int cell zero", func() string { return fmt.Sprint(zeroCell[int]()) })
	try("companion address-taken zero", func() string { return fmt.Sprint(addrZero[[2]int]()) })
	try("new then store", func() string { return fmt.Sprint(*t.Store([2]int{3, 4})) })

	st := &Stack[[2]int]{}
	st.Push([2]int{3, 4})
	c := &Cache[string, [2]int]{m: map[string][2]int{"a": {1, 2}}}

	try("stack pop", func() string { v, ok := st.Pop(); return fmt.Sprint(v, ok) })
	try("cache hit", func() string { v, ok := c.Get("a"); return fmt.Sprint(v, ok) })

	// iter.Pull and Pull2 hold a zero of the element in their state, so they refuse when called (Known issues); Go
	// prints [1 2] true for both.
	seq := func(yield func([2]int) bool) { yield([2]int{1, 2}) }
	seq2 := func(yield func(string, [2]int) bool) { yield("a", [2]int{1, 2}) }
	try("iter.Pull", func() string { next, stop := iter.Pull(seq); defer stop(); v, ok := next(); return fmt.Sprint(v, ok) })
	try("iter.Pull2", func() string {
		next, stop := iter.Pull2(seq2)
		defer stop()
		_, v, ok := next()
		return fmt.Sprint(v, ok)
	})

	// maps.Equal reads its comma-ok value only on a hit (`!ok || v1 != v2`), so a key missing from the second map
	// builds no visible zero.
	m1 := map[string][2]int{"a": {1, 2}}
	try("maps.Equal miss", func() string { return fmt.Sprint(maps.Equal(m1, map[string][2]int{"b": {1, 2}})) })
	try("maps.Equal hit", func() string { return fmt.Sprint(maps.Equal(m1, map[string][2]int{"a": {1, 2}})) })
	try("var zero", func() string { return fmt.Sprint(t.Zero()) })
	try("map miss", func() string { v, ok := t.Get("zz"); return fmt.Sprint(v, ok) })
	try("empty map miss", func() string { v, ok := NewTable[string, [2]int]().Get("zz"); return fmt.Sprint(v, ok) })
	try("sized map miss", func() string {
		sized := &Table[string, [2]int]{m: map[string][2]int{}}
		v, ok := sized.Get("zz")
		return fmt.Sprint(v, ok)
	})
	try("cell map miss", func() string { v, ok := t.GetCell("zz"); return fmt.Sprint(v, ok) })
	try("named result", func() string { return fmt.Sprint(t.Named()) })
	try("blank named result", func() string { return fmt.Sprint(t.Blank()) })
	try("new", func() string { return fmt.Sprint(*t.New()) })
	try("address-taken zero", func() string { return fmt.Sprint(t.AddrZero()) })
	try("deferred named result", func() string { return fmt.Sprint(t.DeferNamed()) })
	try("struct zero", func() string { return fmt.Sprint(zeroCell[[2]int]()) })
	try("empty stack pop", func() string { v, ok := st.Pop(); return fmt.Sprint(v, ok) })
	try("closed channel", func() string { v, ok := drained([2]int{1, 2}); return fmt.Sprint(v, ok) })
	try("closed channel, nothing sent", func() string { v, ok := drained[[2]int](); return fmt.Sprint(v, ok) })
	try("closed channel, made with a length", func() string {
		ch := make(chan [2]int)
		close(ch)
		return fmt.Sprint(receive(ch))
	})
	try("closed channel, select", func() string {
		ch := make(chan [2]int)
		close(ch)
		return fmt.Sprint(selected(ch))
	})
	try("cache miss", func() string { v, ok := c.Get("zz"); return fmt.Sprint(v, ok) })

	try("make([]T, n)", func() string { return fmt.Sprint(fill[[2]int](2)) })
	try("[2]T", func() string { return fmt.Sprint(pairOf[[2]int]()) })
	try("method make([]T, n) element length (Go: 2)", func() string { return fmt.Sprint(len(t.Fill(2)[0])) })
	try("method [2]T element length (Go: 2)", func() string { return fmt.Sprint(len(t.PairOf()[0])) })
	try("function elements (Go: each [0 0])", func() string { return fmt.Sprint(unreached[[2]int]()) })

	fmt.Println("not reached in the conversion:", t.Zero())
}
