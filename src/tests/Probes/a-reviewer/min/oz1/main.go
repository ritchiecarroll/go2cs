package main

import "fmt"

type Arr struct {
	a [2]int
	n int
}

type Opt[T any] struct {
	v  T
	ok bool
}

type Two[T, U any] struct {
	a T
	b U
}

func None[T any]() Opt[T]           { return Opt[T]{} }
func NoneVar[T any]() Opt[T]        { var o Opt[T]; return o }
func NoneNamed[T any]() (o Opt[T])  { return }
func NoneNew[T any]() Opt[T]        { return *new(Opt[T]) }
func NoneOk[T any]() Opt[T]         { return Opt[T]{ok: true} }
func NonePtr[T any]() *Opt[T]       { return &Opt[T]{} }
func Zero[T any]() T                { var z T; return z }
func TwoOf[T, U any](b U) Two[T, U] { return Two[T, U]{b: b} }
func Slice[T any]() []Opt[T]        { return make([]Opt[T], 1) }
func Lit[T any]() []Opt[T]          { return []Opt[T]{{}} }
func MapMiss[T any]() Opt[T]        { return map[string]Opt[T]{}["k"] }

func (o Opt[T]) Reset() Opt[T] { return Opt[T]{} }

func show(id int, f func() Arr) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Printf("%02d PANIC %v\n", id, e)
		}
	}()
	v := f()
	v.a[1] = 7
	fmt.Printf("%02d %+v %d\n", id, v, len(v.a))
}

func main() {
	show(1, func() Arr { return None[Arr]().v })
	show(2, func() Arr { return NoneVar[Arr]().v })
	show(3, func() Arr { return NoneNamed[Arr]().v })
	show(4, func() Arr { return NoneNew[Arr]().v })
	show(5, func() Arr { return NoneOk[Arr]().v })
	show(6, func() Arr { return NonePtr[Arr]().v })
	show(7, func() Arr { return Zero[Opt[Arr]]().v })
	show(8, func() Arr { return Zero[Arr]() })
	show(9, func() Arr { return TwoOf[Arr, int](1).a })
	show(10, func() Arr { return Slice[Arr]()[0].v })
	show(11, func() Arr { return Lit[Arr]()[0].v })
	show(12, func() Arr { return MapMiss[Arr]().v })
	show(13, func() Arr { return Opt[Arr]{ok: true}.Reset().v })
	show(14, func() Arr { return Opt[Arr]{}.v })
	show(15, func() Arr { var o Opt[Arr]; return o.v })
	show(16, func() Arr { return Two[Arr, Opt[Arr]]{}.b.v })
	show(17, func() Arr { return TwoOf[Opt[Arr], int](1).a.v })
	fmt.Printf("%+v\n", None[Arr]())
	fmt.Printf("%v\n", None[Arr]() == Opt[Arr]{})
	fmt.Printf("%v\n", None[Arr]() == NoneVar[Arr]())
}
