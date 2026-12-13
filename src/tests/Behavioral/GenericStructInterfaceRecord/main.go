package main

import (
	"fmt"
	"strconv"
)

// Value, Result, once and listMerger follow k8s.io/kube-openapi's pkg/cached: generic structs converted to a
// generic interface over their own type parameters, by value (Result) and by pointer (once, listMerger).
type Value[T any] interface {
	Get() (value T, etag string, err error)
}

type Result[T any] struct {
	Value T
	Etag  string
	Err   error
}

func (r Result[T]) Get() (T, string, error) { return r.Value, r.Etag, r.Err }

func Static[T any](value T, etag string) Value[T] {
	return Result[T]{Value: value, Etag: etag}
}

type once[T any] struct {
	done   bool
	data   Value[T]
	result Result[T]
}

func (c *once[T]) Get() (T, string, error) {
	if !c.done {
		c.done = true
		c.result.Value, c.result.Etag, c.result.Err = c.data.Get()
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

func (c *listMerger[T, V]) Get() (V, string, error) {
	results := make([]Result[T], len(c.delegates))
	for i, d := range c.delegates {
		results[i].Value, results[i].Etag, results[i].Err = d.Get()
	}
	return c.mergeFn(results)
}

func MergeList[T, V any](mergeFn func([]Result[T]) (V, string, error), delegates []Value[T]) Value[V] {
	return &listMerger[T, V]{mergeFn: mergeFn, delegates: delegates}
}

type counter struct{ n int }

func (c *counter) Get() (int, string, error) {
	c.n++
	return c.n, "c" + strconv.Itoa(c.n), nil
}

func main() {
	s := Static(8, "e8")
	v, e, err := s.Get()
	fmt.Println("static:", v, e, err)

	c := &counter{}
	o := Once[int](c)
	o.Get()
	v, e, _ = o.Get()
	fmt.Println("once:", v, e, "calls:", c.n)

	m := MergeList(func(rs []Result[int]) (string, string, error) {
		sum := 0
		for _, r := range rs {
			sum += r.Value
		}
		return "sum=" + strconv.Itoa(sum), "m", nil
	}, []Value[int]{s, o})
	sv, se, _ := m.Get()
	fmt.Println("merge:", sv, se)

	fmt.Println("static equal:", Static(1, "a") == Static(1, "a"), Static(1, "a") == Static(2, "a"))
	fmt.Println("once equal:", o == o, Once[int](c) == Once[int](c))

	_, isResult := s.(Result[int])
	_, isOnce := o.(*once[int])
	_, isMerger := m.(*listMerger[int, string])
	fmt.Println("asserts:", isResult, isOnce, isMerger)
}
