package main

import (
	"fmt"
	"reflect"
)

func d1(a <-chan int, b chan int, n int) (chan int, chan<- int) { return nil, nil }

type T struct{}

func (T) M(a <-chan int, b chan int, n int) (chan int, chan<- int) { return nil, nil }

func rt[X any](x X) reflect.Type { return reflect.TypeOf(x) }

func eq(n string, a, b reflect.Type) { fmt.Println(n, a == b, a, b) }

func main() {
	base := reflect.TypeOf(d1)
	eq("literal", base, reflect.TypeOf(func(a <-chan int, b chan int, n int) (chan int, chan<- int) { return nil, nil }))
	eq("method value", base, reflect.TypeOf(T{}.M))
	eq("Method", base, reflect.ValueOf(T{}).Method(0).Type())
	eq("nil", base, reflect.TypeOf((func(<-chan int, chan int, int) (chan int, chan<- int))(nil)))
	in := []reflect.Type{reflect.TypeOf((<-chan int)(nil)), reflect.TypeOf((chan int)(nil)), reflect.TypeOf(0)}
	out := []reflect.Type{reflect.TypeOf((chan int)(nil)), reflect.TypeOf((chan<- int)(nil))}
	eq("FuncOf", base, reflect.FuncOf(in, out, false))
	eq("FuncOf literal", reflect.TypeOf(func(<-chan int) {}), reflect.FuncOf(in[:1], nil, false))
	eq("FuncOf both", reflect.TypeOf(func(chan int) {}), reflect.FuncOf(in[1:2], nil, false))
	eq("in 0", base.In(0), in[0])
	eq("in 1", base.In(1), in[1])
	eq("out", base.Out(1), out[1])

	s := [][2]int{{1, 2}}
	m := map[string][2]int{"a": {}}
	f := func(a [][2]int, b map[string][2]int, c *[][2]int, d chan [2]int, e ...[3]int) ([][2]int, []*[4]int) {
		return a, nil
	}
	ft := reflect.TypeOf(f)
	eq("slice", ft.In(0), reflect.TypeOf(s))
	eq("map", ft.In(1), reflect.TypeOf(m))
	eq("ptr", ft.In(2), reflect.TypeOf(&s))
	eq("chan", ft.In(3), reflect.TypeOf(make(chan [2]int)))
	eq("variadic", ft.In(4), reflect.TypeOf([][3]int{}))
	eq("out0", ft.Out(0), reflect.TypeOf(s))
	eq("out1", ft.Out(1), reflect.TypeOf([]*[4]int{}))
	eq("FuncOf dims", ft, reflect.FuncOf([]reflect.Type{ft.In(0), ft.In(1), ft.In(2), ft.In(3), ft.In(4)}, []reflect.Type{ft.Out(0), ft.Out(1)}, true))
	eq("nested", reflect.TypeOf([][2][][3]int{}), reflect.TypeOf(func([][2][][3]int) {}).In(0))
	eq("nested array", reflect.TypeOf([2][][3]int{}), reflect.TypeOf(func([2][][3]int) {}).In(0))
	eq("named", reflect.TypeOf([]pair{}), reflect.TypeOf(func([]pair) {}).In(0))
	eq("key", reflect.TypeOf(map[[2]int]bool{}), reflect.TypeOf(func(map[[2]int]bool) {}).In(0))
	eq("key val", reflect.TypeOf(map[[2]int][3]int{}), reflect.TypeOf(func(map[[2]int][3]int) {}).In(0))
	eq("ptrptr", reflect.TypeOf((**[2]int)(nil)), reflect.TypeOf(func(**[2]int) {}).In(0))
	eq("sliceslice", reflect.TypeOf([][][2]int{}), reflect.TypeOf(func([][][2]int) {}).In(0))
	eq("dirchan", reflect.TypeOf((<-chan [2]int)(nil)), reflect.TypeOf(func(<-chan [2]int) {}).In(0))
	eq("generic", rt(s), ft.In(0))
}

type pair [2]int
