package main

import "fmt"

type GetPair[K comparable, V any] interface{ Get(k int) V }
type IntGet struct{}

func (IntGet) Get(k int) int { return 42 + k }

type Inner struct{ n int }

func (i *Inner) Name() string { i.n++; return fmt.Sprint("inner ", i.n) }

type Option[T any] interface{ Name() string }
type Outer struct{ Inner }
type Deep struct{ *Outer }

func ptr[T any](o *Outer) Option[T]  { return o }
func deep[T any](o *Outer) Option[T] { return Deep{o} }
func arr[T any]() Option[T]          { return Arr{1, 2} }

type Arr [2]int

func (a Arr) Name() string { return fmt.Sprint("arr ", a) }

func main() {
	o := &Outer{}
	fmt.Println(ptr[int](o).Name(), deep[int](o).Name(), o.n, arr[int]().Name(), arr[int]() == Option[int](Arr{1, 2}))

}
