// ReflectDefinedFuncAndChan uses defined func and channel types through reflect. MakeFunc of a defined type answers a value
// of that type, with its methods, a variadic one too. Select takes a value of a defined channel type as it takes a plain
// one. PkgPath is empty for a struct type without a name.
package main

import (
	"fmt"
	"reflect"
)

type Fn func(int, ...string) (string, error)

func (f Fn) Name() string { s, _ := f(1, "n"); return "Fn " + s }

type H func(int) int

func (h H) Do(x int) int { return h(x) }

type Doer interface{ Do(int) int }

type G[T any] func(T) T

func (g G[T]) Twice(x T) T { return g(g(x)) }

type S struct {
	F   Fn
	H   H
	U   func(int) int
	G   G[string]
	In  struct{ Z int }
	In2 struct{ z int }
}

func try(n string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", r)
		}
	}()
	f()
}

type C chan int
type CR <-chan string
type GC[T any] chan T
type Pt struct{ X int }

func (c C) Len() int { return len(c) }

func sel(cases ...reflect.SelectCase) {
	try("select", func() {
		i, v, ok := reflect.Select(cases)
		if v.IsValid() {
			fmt.Println(i, v, v.Type(), ok)
		} else {
			fmt.Println(i, ok)
		}
	})
}

func selects() {
	rc := func(c any) reflect.SelectCase {
		return reflect.SelectCase{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(c)}
	}
	sd := func(c, v any) reflect.SelectCase {
		return reflect.SelectCase{Dir: reflect.SelectSend, Chan: reflect.ValueOf(c), Send: reflect.ValueOf(v)}
	}
	def := reflect.SelectCase{Dir: reflect.SelectDefault}
	c := make(C, 2)
	sel(rc(c), def)
	c <- 4
	sel(rc(c), def)
	sel(def, sd(c, 7))
	fmt.Println(c.Len(), <-c)
	sel(sd(c, 8))
	sel(rc(c))
	close(c)
	sel(rc(c))
	sel(sd(c, 8))
	s := make(chan string, 1)
	s <- "x"
	sel(rc(CR(s)), rc(C(nil)))
	sel(rc(C(nil)), sd(C(nil), 1), def)
	g := make(GC[Pt], 1)
	sel(sd(g, Pt{3}))
	sel(rc(g))
	u := make(C)
	go func() { u <- 11 }()
	sel(rc(C(nil)), rc(u))
	done := make(chan bool)
	go func() { sel(sd(u, 12)); done <- true }()
	x := <-u
	<-done
	fmt.Println(x)
	p := make(chan int, 1)
	p <- 1
	sel(rc(p))
}

func main() {
	defer selects()
	inc := func(a []reflect.Value) []reflect.Value { return []reflect.Value{reflect.ValueOf(int(a[0].Int()) + 1)} }
	try("pkg", func() {
		t := reflect.TypeOf(S{})
		for i := range t.NumField() {
			fmt.Printf("%s %q %q %v\n", t.Field(i).Name, t.Field(i).Type.PkgPath(), t.Field(i).Type.Name(), t.Field(i).Type)
		}
		fmt.Printf("%q %q\n", reflect.TypeOf(struct{ A int }{}).PkgPath(), reflect.TypeOf([]S{}).PkgPath())
	})
	try("H", func() {
		v := reflect.MakeFunc(reflect.TypeFor[H](), inc)
		fmt.Println(v.Type(), v.NumMethod())
		fmt.Println(v.Interface().(H)(1))
	})
	try("H2", func() {
		v := reflect.MakeFunc(reflect.TypeFor[H](), inc)
		fmt.Println(v.Interface().(Doer).Do(4), v.Method(0).Call([]reflect.Value{reflect.ValueOf(7)})[0])
	})
	try("H3", func() {
		v := reflect.MakeFunc(reflect.TypeFor[H](), inc)
		fmt.Println(v.Call([]reflect.Value{reflect.ValueOf(7)})[0])
		fmt.Printf("%T\n", v.Interface())
	})
	try("Fn", func() {
		v := reflect.MakeFunc(reflect.TypeFor[Fn](), func(a []reflect.Value) []reflect.Value {
			return []reflect.Value{reflect.ValueOf(fmt.Sprint(a[0], a[1], a[1].Len())), reflect.Zero(reflect.TypeFor[error]())}
		})
		f := v.Interface().(Fn)
		fmt.Println(f(3, "a", "b"))
		fmt.Println(f.Name())
	})
	try("G", func() {
		v := reflect.MakeFunc(reflect.TypeFor[G[string]](), func(a []reflect.Value) []reflect.Value {
			return []reflect.Value{reflect.ValueOf(a[0].String() + "!")}
		})
		fmt.Println(v.Interface().(G[string]).Twice("x"), v.Type())
	})
	try("set", func() {
		var s S
		v := reflect.ValueOf(&s).Elem()
		for _, i := range []int{1, 2} {
			v.Field(i).Set(reflect.MakeFunc(v.Field(i).Type(), inc))
		}
		fmt.Println(s.H(1), s.H.Do(2), s.U(3))
		v.Field(3).Set(reflect.MakeFunc(v.Field(3).Type(), func(a []reflect.Value) []reflect.Value { return a }))
		fmt.Println(s.G.Twice("q"))
	})
	try("u", func() {
		fmt.Println(reflect.MakeFunc(reflect.TypeFor[func(int) int](), inc).Interface().(func(int) int)(5))
		fmt.Println(reflect.MakeFunc(reflect.TypeFor[func(int) int](), inc).Convert(reflect.TypeFor[H]()).Interface().(H).Do(5))
	})
}
