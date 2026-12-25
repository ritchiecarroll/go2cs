package main

import (
	"fmt"
	"strconv"
)

// Value, Result, once and listMerger follow k8s.io/kube-openapi's pkg/cached: generic structs converted to a
// generic interface over their own type parameters, by value (Result) and by pointer (once, listMerger).
type Value[T any] interface {
	lock() (value T, etag string, err error)
}

type Result[T any] struct {
	Value T
	Etag  string
	Err   error
}

func (r Result[T]) lock() (T, string, error) { return r.Value, r.Etag, r.Err }

func Static[T any](value T, etag string) Value[T] {
	return Result[T]{Value: value, Etag: etag}
}

type once[T any] struct {
	done   bool
	data   Value[T]
	result Result[T]
}

func (c *once[T]) lock() (T, string, error) {
	if !c.done {
		c.done = true
		c.result.Value, c.result.Etag, c.result.Err = c.data.lock()
	}
	return c.result.Value, c.result.Etag, c.result.Err
}

func Once[T any](d Value[T]) Value[T] {
	return &once[T]{data: d}
}

// listMerger satisfies Value[V], its SECOND type parameter.
type listMerger[T, V any] struct {
	mergeFn   func([]Result[T]) (V, string, error)
	delegates []Value[T]
}

func (c *listMerger[T, V]) lock() (V, string, error) {
	results := make([]Result[T], len(c.delegates))
	for i, d := range c.delegates {
		results[i].Value, results[i].Etag, results[i].Err = d.lock()
	}
	return c.mergeFn(results)
}

func MergeList[T, V any](mergeFn func([]Result[T]) (V, string, error), delegates []Value[T]) Value[V] {
	return &listMerger[T, V]{mergeFn: mergeFn, delegates: delegates}
}

// Pair names its arguments in the reverse order of swapFunc's parameters: a generic func type converted to a
// generic interface over a PERMUTATION of its own type parameters.
type Pair[K, E any] interface{ event() K }

type swapFunc[K, E any] func() (E, K)

func (f swapFunc[K, E]) event() E {
	e, _ := f()
	return e
}

func Swap[K, E any](fn func() (E, K)) Pair[E, K] { return swapFunc[K, E](fn) }

type counter struct{ n int }

func (c *counter) lock() (int, string, error) {
	c.n++
	return c.n, "c" + strconv.Itoa(c.n), nil
}

func main() {
	s := Static(8, "e8")
	v, e, err := s.lock()
	fmt.Println("static:", v, e, err)

	c := &counter{}
	o := Once[int](c)
	o.lock()
	v, e, _ = o.lock()
	fmt.Println("once:", v, e, "calls:", c.n)

	m := MergeList(func(rs []Result[int]) (string, string, error) {
		sum := 0
		for _, r := range rs {
			sum += r.Value
		}
		return "sum=" + strconv.Itoa(sum), "m", nil
	}, []Value[int]{s, o})
	sv, se, _ := m.lock()
	fmt.Println("merge:", sv, se)

	fmt.Println("static equal:", Static(1, "a") == Static(1, "a"), Static(1, "a") == Static(2, "a"))
	fmt.Println("once equal:", o == o, Once[int](c) == Once[int](c))

	_, isResult := s.(Result[int])
	_, isOnce := o.(*once[int])
	_, isMerger := m.(*listMerger[int, string])
	fmt.Println("asserts:", isResult, isOnce, isMerger)

	p := Swap[int](func() (string, int) { return "s", 4 })
	_, isSwap := p.(swapFunc[int, string])
	fmt.Println("swap:", p.event(), isSwap)
}
