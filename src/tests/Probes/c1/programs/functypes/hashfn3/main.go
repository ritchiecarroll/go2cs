package main

import (
	"fmt"
	"reflect"
)

func run() {
	type local func(int) [3]int
	type gen struct{ f local }
	f := local(func(n int) [3]int { return [3]int{n} })
	fmt.Println(reflect.TypeOf(gen{}).Field(0).Type == reflect.TypeOf(f), reflect.TypeOf(f))
}

type G[T any] func(T) [2]T

func (g G[T]) call(v T) T { return g(v)[1] }

type W struct{ v int }

func (w W) pair(n int) [2]int { return [2]int{w.v, n} }

type X[T any] struct{ v T }

func (x *X[T]) pair(n T) [2]T { return [2]T{x.v, n} }

func two[T any](v T) [2]T { return [2]T{v, v} }

func main() {
	run()
	w := W{1}
	x := X[int]{2}
	for i, g := range []G[int]{two[int], w.pair, x.pair, func(n int) [2]int { return [2]int{n, 4} }, nil} {
		t := reflect.TypeOf(g)
		fmt.Println(i, t == reflect.TypeFor[G[int]](), t, t.Out(0), t.Out(0).Len())
		if g != nil {
			fmt.Println(g.call(5), g(6), reflect.ValueOf(g).Call([]reflect.Value{reflect.ValueOf(7)})[0].Interface())
		}
	}
	fmt.Println(reflect.TypeFor[G[string]]().Out(0), reflect.TypeFor[G[string]]() == reflect.TypeFor[G[int]]())
	fmt.Println(reflect.Zero(reflect.TypeFor[G[string]]().Out(0)).Len())
}
