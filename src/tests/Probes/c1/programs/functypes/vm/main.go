package main

import (
	"fmt"
	"reflect"
)

type T struct{}

func (T) V(c <-chan int, xs ...int) (r [2]int)   { return [2]int{cap(c), len(xs)} }
func (*T) P(f func([2]int), xs ...string) string { return fmt.Sprint(len(xs)) }

type I interface {
	V(<-chan int, ...int) [2]int
}

func ret(t T) (any, any)                                { return t.V, (&t).P }
func many(t T) (func(<-chan int, ...int) [2]int, error) { return t.V, nil }

func main() {
	t := T{}
	var i I = t
	for _, f := range []any{t.V, i.V, t.P, I.V, T.V, (*T).P} {
		fmt.Println(reflect.TypeOf(f))
	}
	a, b := ret(t)
	fmt.Println(reflect.TypeOf(a), reflect.TypeOf(b), a.(func(<-chan int, ...int) [2]int)(nil, 1, 2))
	var x, e any = many(t)
	fmt.Println(reflect.TypeOf(x), e)
	m := map[string]any{"v": t.V, "f": struct{ F func(...[2]int) }{}}
	fmt.Println(reflect.TypeOf(m["v"]), reflect.ValueOf(m["v"]).Call([]reflect.Value{reflect.ValueOf(make(chan int, 3)), reflect.ValueOf(4)})[0])
	switch g := a.(type) {
	case func(chan<- int, ...int) [2]int:
		fmt.Println("send", g == nil)
	case func(<-chan int, ...int) [2]int:
		fmt.Println("recv", g(nil))
	}
}
