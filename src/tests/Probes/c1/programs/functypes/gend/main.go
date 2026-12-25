package main

import (
	"fmt"
	"reflect"
)

type P[T any] func(T) (T, [2]int)
type K[T any] func() [2]T
type M[T any] func(f func(T, [2]int))

func try(n string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(n, "PANIC", e)
		}
	}()
	fmt.Println(n, f())
}

func p3(a [3]int) ([3]int, [2]int) { return a, [2]int{} }
func p4(a [4]int) ([4]int, [2]int) { return a, [2]int{} }
func k3() [2][3]int                { return [2][3]int{} }
func k4() [2][4]int                { return [2][4]int{} }
func m3(f func([3]int, [2]int))    {}

func main() {
	a, b := P[[3]int](p3), P[[4]int](p4)
	c, d := K[[3]int](k3), K[[4]int](k4)
	try("p out", func() any { return reflect.TypeOf(a).Out(0).Len() })
	try("p2 out", func() any { return reflect.TypeOf(a).Out(1).Len() })
	try("p same", func() any { return reflect.TypeOf(any(a)) == reflect.TypeOf(any(b)) })
	try("k out", func() any { return reflect.TypeOf(c).Out(0).Len() })
	try("k elem", func() any { return reflect.TypeOf(c).Out(0).Elem().Len() })
	try("k same", func() any { return reflect.TypeOf(any(c)) == reflect.TypeOf(any(d)) })
	try("k for", func() any {
		return reflect.TypeFor[K[int]]() == reflect.TypeOf(K[int](func() [2]int { return [2]int{} }))
	})
	try("m", func() any { return reflect.TypeOf(M[[3]int](m3)).In(0).In(0).Len() })
	try("call", func() any { return reflect.ValueOf(a).Call([]reflect.Value{reflect.ValueOf([3]int{1})})[0].Interface() })
}
