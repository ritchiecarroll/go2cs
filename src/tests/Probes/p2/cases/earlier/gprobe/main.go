package main

import "fmt"

type TypedLimiter[T any] interface{ When(item T) int }

type Plain interface{ When(item any) int }

type impl struct{}

func (impl) When(item any) int { return len(fmt.Sprint(item)) }

type Box[T any] struct{ v T }

func (b *Box[T]) Set(v T) { b.v = v }

func Put[T any](v T, w any) {}

func main() {
	var l TypedLimiter[any] = impl{}
	var p Plain = impl{}
	b := &Box[any]{}
	b.Set("abc")
	Put[int](1, "w")
	fmt.Println(l.When("xyz"), p.When("xyz"), b.v)
}
