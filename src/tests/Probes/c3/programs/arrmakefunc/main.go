package main

import (
	"fmt"
	"reflect"
)

type S struct {
	N int
	A [2]int
}

func main() {
	same := func(a []reflect.Value) []reflect.Value { return a }
	x := [3]int{1, 2, 3}
	f := reflect.MakeFunc(reflect.TypeFor[func([3]int) [3]int](), same).Interface().(func([3]int) [3]int)
	y := f(x)
	y[0] = 100
	fmt.Println("array", x, y)

	s := S{1, [2]int{2, 3}}
	g := reflect.MakeFunc(reflect.TypeFor[func(S) S](), same).Interface().(func(S) S)
	t := g(s)
	s.A[0] = 50
	fmt.Println("struct", s, t)

	var kept []reflect.Value
	h := reflect.MakeFunc(reflect.TypeFor[func([3]int)](), func(a []reflect.Value) []reflect.Value { kept = append(kept, a...); return nil }).Interface().(func([3]int))
	h(x)
	x[1] = 200
	fmt.Println("kept", x, kept[0])

	var swap func(a, b [2]int) ([2]int, [2]int)
	fn := reflect.ValueOf(&swap).Elem()
	fn.Set(reflect.MakeFunc(fn.Type(), func(a []reflect.Value) []reflect.Value { return []reflect.Value{a[1], a[0]} }))
	p, q := [2]int{1, 1}, [2]int{2, 2}
	r, u := swap(p, q)
	p[0], q[0] = 7, 8
	fmt.Println("swap", r, u)

	v := reflect.ValueOf(func(a [3]int) [3]int { a[0] = -1; return a })
	z := [3]int{1, 2, 3}
	o := v.Call([]reflect.Value{reflect.ValueOf(z)})[0].Interface().([3]int)
	fmt.Println("call", z, o)
	m := reflect.ValueOf(s).Field(1)
	s.A[1] = 77
	fmt.Println("field", m, s)
}
