package main

import (
	"fmt"
	"reflect"
)

type H func(<-chan int, [2]int) chan<- string
type G[T any] struct{ F func(T, [2]int) T }
type R struct {
	A, B func(chan<- int)
	c    func() [3]int
	M    map[string]func([2]int)
}
type W interface{ Do(<-chan int, [2]int) }
type w struct{}

func (w) Do(<-chan int, [2]int)           {}
func (w) V(xs ...<-chan int)              {}
func gen[T any](v T) any                  { return func(a T, b [2]int) T { return a } }
func gnil[T any]() any                    { var f func(T, [2]int) T; return f }
func decl[T any](a T, b [2]int) (r T)     { return a }
func gdecl[T any]() any                   { return decl[T] }
func ret() (any, func(<-chan int))        { return func(chan<- int) {}, nil }
func variadic(as ...any)                  { fmt.Println(reflect.TypeOf(as[0]), len(as)) }
func eq(a, b any)                         { fmt.Println(reflect.TypeOf(a) == reflect.TypeOf(b), reflect.TypeOf(a), reflect.TypeOf(b)) }

func main() {
	var h H
	fmt.Println(reflect.TypeOf(h), reflect.TypeOf(h).In(0), reflect.TypeOf(h).In(1), reflect.TypeOf(h).Out(0))
	eq(gen([3]int{}), gnil[[3]int]())
	eq(gen(1), gnil[int]())
	eq(gdecl[[3]int](), gen([3]int{}))
	eq(G[[3]int]{}.F, G[int]{}.F)
	fmt.Println(reflect.TypeOf(G[string]{}).Field(0).Type)
	r := R{A: func(chan<- int) {}, c: func() [3]int { return [3]int{} }, M: map[string]func([2]int){"a": func([2]int) {}}}
	rv := reflect.ValueOf(&r).Elem()
	for i := range rv.NumField() {
		fmt.Println(rv.Type().Field(i).Type, rv.Field(i).Type())
	}
	eq(r.A, r.B)
	rv.Field(1).Set(rv.Field(0))
	eq(r.A, r.B)
	fmt.Println(r.B != nil)
	func() {
		defer func() { fmt.Println(recover()) }()
		rv.Field(0).Set(reflect.ValueOf(func(<-chan int) {}))
	}()
	var i W = w{}
	eq(i.Do, w{}.Do)
	eq(w.Do, W.Do)
	eq(w{}.V, func(...<-chan int) {})
	a, b := ret()
	eq(a, b)
	eq(b, (func(<-chan int))(nil))
	variadic(func(<-chan int) [2]int { return [2]int{} }, 1)
	switch x := a.(type) {
	case func(<-chan int):
		fmt.Println("recv", x != nil)
	case func(chan<- int):
		fmt.Println("send", x != nil)
	}
	_, ok := a.(func(<-chan int))
	fmt.Println(ok)
	fp := &r.A
	fmt.Println(reflect.TypeOf(fp), reflect.TypeOf(&fp))
	n := reflect.New(reflect.TypeOf(r.A))
	fmt.Println(n.Type(), n.Elem().Type())
	n.Elem().Set(reflect.ValueOf(r.A))
	fmt.Println(n.Elem().IsNil(), reflect.TypeOf(n.Elem().Interface()))
	m := reflect.MakeFunc(reflect.TypeOf(r.c), func([]reflect.Value) []reflect.Value { return []reflect.Value{reflect.ValueOf([3]int{1, 2, 3})} })
	fmt.Println(m.Interface().(func() [3]int)(), m.Type(), reflect.TypeOf(m.Interface()))
	fmt.Println(reflect.Zero(reflect.TypeOf(r.A)).Type(), reflect.TypeOf(reflect.Zero(reflect.TypeOf(r.A)).Interface()))
	fmt.Println(reflect.DeepEqual(r.M["b"], (func([2]int))(nil)), reflect.TypeOf(r.M["b"]))
	fmt.Printf("%T %T %T\n", r.A, r.c, H(nil))
}

func init() {
	try := func(name string, f func()) {
		defer func() { fmt.Println(name, recover()) }()
		f()
	}
	n2, n3 := (func([2]int))(nil), (func([3]int))(nil)
	for _, a := range []any{n2, n3, func([2]int) {}, func(<-chan int) {}, (func(chan<- int))(nil), w{}.Do} {
		_, a2 := a.(func([2]int))
		_, a3 := a.(func([3]int))
		_, r := a.(func(<-chan int))
		_, s := a.(func(chan<- int))
		_, d := a.(func(<-chan int, [2]int))
		fmt.Println(a2, a3, r, s, d)
		try("assert", func() { _ = a.(func(<-chan int)) })
	}
	var f func([4]int) <-chan int
	pf := &f
	eq(pf, new(func([4]int) <-chan int))
	fmt.Println(reflect.TypeOf(pf).Elem() == reflect.TypeOf(f), reflect.ValueOf(pf).Elem().Type() == reflect.TypeOf(f))
	set := func(p any, v any) { reflect.ValueOf(p).Elem().Set(reflect.ValueOf(v)) }
	set(&f, func(a [4]int) <-chan int { return make(chan int, a[1]) })
	fmt.Println(cap(f([4]int{1, 5})))
	set(&f, reflect.Zero(reflect.TypeOf(&f).Elem()).Interface())
	fmt.Println(f == nil)
	sv := reflect.ValueOf(&struct{ F func([4]int) }{}).Elem()
	fmt.Println(sv.Field(0).Addr().Type(), sv.Type(), sv.Field(0).Addr().Elem().Type() == sv.Type().Field(0).Type)
	fmt.Println(reflect.FuncOf([]reflect.Type{reflect.TypeOf([4]int{})}, nil, false) == reflect.TypeOf(func([4]int) {}))
	fmt.Println(reflect.PointerTo(reflect.TypeOf(f)) == reflect.TypeOf(&f), reflect.TypeOf([]func([4]int){nil}[0]))
}
