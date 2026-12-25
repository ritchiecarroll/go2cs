package main

import "fmt"

type Accessor[T any] interface {
	Get() T
	Set(value T)
}
type Embedded[T any] struct{ value T }

func (a *Embedded[T]) Get() T  { return a.value }
func (a *Embedded[T]) Set(v T) { a.value = v }

type Multi[T comparable] struct{ acc Accessor[[]T] }
type Input struct{ acc Accessor[string] }

func NewMulti[T comparable]() *Multi[T] { return &Multi[T]{acc: &Embedded[[]T]{}} }
func NewInput() *Input                  { return &Input{acc: &Embedded[string]{}} }

func main() {
	m := NewMulti[int]()
	m.acc.Set([]int{1, 2})
	i := NewInput()
	i.acc.Set("x")
	fmt.Println(m.acc.Get(), i.acc.Get())
}
